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
    // Earlier versions of the login page sent the identifier as "username".
    Username string `json:"username"`
    Password string `json:"password"`
}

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
    user, err := a.Store.GetUserForLogin(identifier)
    if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(form.Password)) != nil {
        problem(w, 401, "Incorrect username, email or password")
        return
    }
    a.startSession(w, r, user)
}

// Give the browser a random token. SQLite only needs its SHA-256 hash.
func (a *App) startSession(w http.ResponseWriter, r *http.Request, user database.User) {
    bytes := make([]byte, 32)
    if _, err := rand.Read(bytes); err != nil {
        problem(w, 500, "Could not create session")
        return
    }
    token := base64.RawURLEncoding.EncodeToString(bytes)
    expires := time.Now().Add(sessionDays * 24 * time.Hour)
    code, digest, err := newRecoveryCode()
    if err != nil {
        problem(w, 500, "Could not prepare account recovery")
        return
    }
    tx, err := a.Store.DB.Begin()
    if err != nil {
        problem(w, 500, "Could not create session")
        return
    }
    defer tx.Rollback()
    // Check the password hash again in case a reset happened during login.
    result, err := tx.Exec(`INSERT INTO sessions(user_id,token_hash,expires_at)
        SELECT id,?,? FROM users
        WHERE id=? AND password_hash=?`,
        tokenHash(token), expires.Unix(), user.ID, user.PasswordHash)
    if err != nil {
        problem(w, 500, "Could not create session")
        return
    }
    if count, _ := result.RowsAffected(); count != 1 {
        problem(w, 401, "Sign in again")
        return
    }
    // A user who registered before recovery codes existed gets one on first login.
    result, err = tx.Exec("INSERT INTO recovery_codes VALUES(?,?) ON CONFLICT(user_id) DO NOTHING", user.ID, digest)
    if err != nil || tx.Commit() != nil {
        problem(w, 500, "Could not complete sign-in")
        return
    }
    http.SetCookie(w, &http.Cookie{
        Name: sessionCookie, Value: token, Path: "/", HttpOnly: true,
        SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil,
        Expires: expires, MaxAge: sessionDays * 24 * 3600,
    })
    if count, _ := result.RowsAffected(); count == 1 {
        respond(w, 200, struct {
            database.User
            RecoveryCode string `json:"recovery_code"`
        }{user, code})
        return
    }
    respond(w, 200, user)
}

func tokenHash(token string) string {
    h := sha256.Sum256([]byte(token))
    return hex.EncodeToString(h[:])
}

func (a *App) currentUser(r *http.Request) (database.User, error) {
    cookie, err := r.Cookie(sessionCookie)
    if err != nil || len(cookie.Value) != 43 {
        return database.User{}, errors.New("missing session")
    }
    return a.Store.LookupSession(tokenHash(cookie.Value))
}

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
        a.Hub.CloseSession(hash)
    }
    http.SetCookie(w, &http.Cookie{
        Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
        SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: -1,
    })
    respond(w, 200, map[string]string{"message": "Logged out"})
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
    user, err := a.currentUser(r)
    if err != nil {
        problem(w, 401, "Please log in")
        return
    }
    respond(w, 200, user)
}
