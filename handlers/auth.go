package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"enchat/database"

	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "enchat_session"
const sessionDays = 7

type credentials struct {
	Identifier string `json:"identifier"`
	Username   string `json:"username"`
	Password   string `json:"password"`
}

// Login using username or email.
func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		problem(w, 403, "Invalid request origin")
		return
	}

	var form credentials

	if err := readBody(w, r, &form); err != nil {
		problem(w, 400, "Invalid JSON request")
		return
	}

	identifier := strings.TrimSpace(form.Identifier)

	if identifier == "" {
		identifier = strings.TrimSpace(form.Username)
	}

	if len(identifier) > 254 || len(form.Password) > 72 {
		problem(w, 400, "Invalid credentials")
		return
	}

	// Find the account in SQLite.
	user, err := a.Store.GetUserForLogin(identifier)

	// Compare the entered password with the saved hash.
	if err != nil ||
		bcrypt.CompareHashAndPassword(
			[]byte(user.PasswordHash),
			[]byte(form.Password),
		) != nil {

		problem(w, 401, "Incorrect username, email or password")
		return
	}

	a.startSession(w, r, user)
}

// Create a random login session.
func (a *App) startSession(
	w http.ResponseWriter,
	r *http.Request,
	user database.User,
) {
	bytes := make([]byte, 32)

	if _, err := rand.Read(bytes); err != nil {
		problem(w, 500, "Could not create session")
		return
	}

	token := base64.RawURLEncoding.EncodeToString(bytes)

	expires := time.Now().Add(
		sessionDays * 24 * time.Hour,
	)

	// Save the token hash in SQLite.
	err := a.Store.CreateSession(
		user.ID,
		tokenHash(token),
		expires.Unix(),
	)

	if err != nil {
		problem(w, 500, "Could not create session")
		return
	}

	// Send the original session token to the browser.
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil,
		Expires:  expires,
		MaxAge:   sessionDays * 24 * 3600,
	})

	respond(w, 200, user)
}

// Hash the session token using SHA-256.
func tokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Identify the currently logged-in user.
func (a *App) currentUser(r *http.Request) (database.User, error) {
	cookie, err := r.Cookie(sessionCookie)

	if err != nil || len(cookie.Value) != 43 {
		return database.User{}, errors.New("missing session")
	}

	return a.Store.LookupSession(tokenHash(cookie.Value))
}

// Log out and remove the session.
func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		problem(w, 403, "Invalid request origin")
		return
	}

	if _, err := a.currentUser(r); err != nil {
		problem(w, 401, "Please log in")
		return
	}

	if cookie, err := r.Cookie(sessionCookie); err == nil {
		hash := tokenHash(cookie.Value)

		if err := a.Store.DeleteSession(hash); err != nil {
			problem(w, 500, "Could not log out")
			return
		}
	}

	// Remove the browser cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil,
		MaxAge:   -1,
	})

	respond(w, 200, map[string]string{
		"message": "Logged out",
	})
}

// Return the currently logged-in account.
func (a *App) me(w http.ResponseWriter, r *http.Request) {
	user, err := a.currentUser(r)

	if err != nil {
		problem(w, 401, "Please log in")
		return
	}

	respond(w, 200, user)
}
