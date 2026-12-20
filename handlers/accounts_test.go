package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"enchat/database"
	"golang.org/x/crypto/bcrypt"
)

func newTestPassword(t *testing.T) string {
	t.Helper()
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(data[:])
}

func newTestApp(t *testing.T) (*App, *http.ServeMux) {
	t.Helper()
	store, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	key := newTestKey(t)
	app := New(store, key)
	mux := http.NewServeMux()
	app.Routes(mux)
	return app, mux
}

func postAccount(t *testing.T, mux *http.ServeMux, path string, fields map[string]string, want int) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", path, bytes.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s: want status %d, got %d", path, want, response.Code)
	}
	return response
}

func TestRegistrationRequiresFourFieldsAndUniqueEmail(t *testing.T) {
	_, mux := newTestApp(t)
	password := newTestPassword(t)
	for _, tc := range []struct {
		test, name, username, email, password string
		want                                  int
	}{
		{"blank name", "  ", "reader", "reader@example.test", password, 400},
		{"missing username", "Reader", "", "reader@example.test", password, 400},
		{"missing email", "Reader", "reader", "", password, 400},
		{"invalid email", "Reader", "reader", "local:1", password, 400},
		{"missing password", "Reader", "reader", "reader@example.test", "", 400},
		{"valid registration", "Reader", "reader", " Reader+Chat@Example.test ", password, 201},
		{"duplicate username", "Other", "reader", "new@example.test", password, 409},
		{"duplicate email", "Second Reader", "reader_two", "READER+CHAT@example.TEST", password, 409},
		{"reuse rolled-back username", "Second Reader", "reader_two", "second@example.test", password, 201},
	} {
		t.Run(tc.test, func(t *testing.T) {
			postAccount(t, mux, "/api/register", map[string]string{
				"name": tc.name, "username": tc.username, "email": tc.email, "password": tc.password,
			}, tc.want)
		})
	}
	postAccount(t, mux, "/api/login", map[string]string{
		"identifier": "READER+chat@EXAMPLE.TEST", "password": password,
	}, 200)
}

func TestLegacyUsernameLoginAndRecovery(t *testing.T) {
	app, mux := newTestApp(t)
	password := newTestPassword(t)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	// Earlier installations used local:<id> for an account without an email.
	resultRow, err := app.Store.DB.Exec(
		"INSERT INTO users(username,password_hash,created_at) VALUES(?,?,datetime('now'))",
		"old_reader", string(hash))
	if err != nil {
		t.Fatal(err)
	}
	id, err := resultRow.LastInsertId()
	user := database.User{ID: id, Username: "old_reader"}
	if err != nil {
		t.Fatal(err)
	}
	placeholder := fmt.Sprintf("local:%d", user.ID)
	_, err = app.Store.DB.Exec("INSERT INTO profiles(user_id,name,email) VALUES(?,?,?)",
		user.ID, "Old Reader", placeholder)
	if err != nil {
		t.Fatal(err)
	}
	response := postAccount(t, mux, "/api/login", map[string]string{
		"username": user.Username, "password": password,
	}, 200)
	var result struct {
		ID   int64  `json:"id"`
		Code string `json:"recovery_code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.ID != user.ID || result.Code == "" {
		t.Fatal("legacy account without a recovery code should receive one on its first sign-in")
	}
	postAccount(t, mux, "/api/login", map[string]string{"identifier": placeholder, "password": password}, 401)
	newPassword := newTestPassword(t)
	postAccount(t, mux, "/api/reset", map[string]string{
		"username": user.Username, "code": result.Code, "password": newPassword,
	}, 201)
	postAccount(t, mux, "/api/login", map[string]string{
		"identifier": user.Username, "password": newPassword,
	}, 200)
}

// Each reset should replace the code and revoke every session for that account.
func TestResetAndSessionRevocation(t *testing.T) {
	app, mux := newTestApp(t)
	password := newTestPassword(t)
	next := newTestPassword(t)
	register := postAccount(t, mux, "/api/register", map[string]string{
		"name": "Tra", "username": "tra", "email": "tra@example.test", "password": password,
	}, 201)
	readCode := func(r *httptest.ResponseRecorder) string {
		t.Helper()
		var result struct {
			Code string `json:"recovery_code"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil || result.Code == "" {
			t.Fatal("Missing recovery code")
		}
		return result.Code
	}
	code := readCode(register)
	var digest []byte
	if err := app.Store.DB.QueryRow("SELECT digest FROM recovery_codes").Scan(&digest); err != nil || !bytes.Equal(digest, recoveryDigest(code)) {
		t.Fatal("Expected the code digest in SQLite")
	}
	login := func(id, pw string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return postAccount(t, mux, "/api/login", map[string]string{"identifier": id, "password": pw}, want)
	}
	first := login("tra", password, 200)
	second := login("TRA@example.test", password, 200)
	if bytes.Contains(first.Body.Bytes(), []byte("recovery_code")) {
		t.Fatal("Code was issued twice")
	}
	checkSessions := func(want int) {
		t.Helper()
		for _, session := range []*httptest.ResponseRecorder{first, second} {
			req := httptest.NewRequest("GET", "/api/me", nil)
			cookies := session.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatal("Missing session cookie")
			}
			req.AddCookie(cookies[0])
			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)
			if rr.Code != want {
				t.Fatalf("Session status %d, want %d", rr.Code, want)
			}
		}
	}
	reset := func(c, pw string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return postAccount(t, mux, "/api/reset", map[string]string{"username": "tra", "code": c, "password": pw}, want)
	}
	reset("000000-000000-000000-000000", next, 400)
	checkSessions(200)
	replacement := readCode(reset(code, next, 201))
	if replacement == code {
		t.Fatal("Code did not change")
	}
	checkSessions(401)
	reset(code, newTestPassword(t), 400)
	login("tra", password, 401)
	login("tra@example.test", next, 200)
	final := newTestPassword(t)
	reset(replacement, final, 201)
	login("tra", final, 200)
}

// Each test gets its own temporary AES key. It never opens the server key file.
func newTestKey(t *testing.T) []byte {
	t.Helper()

	key := make([]byte, 32) // 32 bytes = 256 bits
	_, err := rand.Read(key)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
