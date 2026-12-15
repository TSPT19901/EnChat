package handlers

import (
"net/http"
"net/mail"
"regexp"
"strings"
"time"
"unicode/utf8"

"golang.org/x/crypto/bcrypt"
)

var usernameRule = regexp.MustCompile(`^[A-Za-z0-9_]{3,24}$`)

// register validates the four fields before writing anything to SQLite.
func (a *App) register(w http.ResponseWriter, r *http.Request) {
var form struct {
Name, Username, Email, Password string
}
if !sameOrigin(r) || readBody(w, r, &form) != nil {
problem(w, 400, "Invalid request")
return
}
form.Username = strings.TrimSpace(form.Username)
if !usernameRule.MatchString(form.Username) || len(form.Password) < 8 || len(form.Password) > 72 {
problem(w, 400, "Use 3-24 letters, numbers or underscores for your username and an 8-72 byte password.")
return
}
form.Name = strings.TrimSpace(form.Name)
if form.Name == "" || utf8.RuneCountInString(form.Name) > 80 {
problem(w, 400, "Enter a display name of 1-80 characters.")
return
}
form.Email = strings.ToLower(strings.TrimSpace(form.Email))
address, err := mail.ParseAddress(form.Email)
if err != nil || address.Address != form.Email || len(form.Email) > 254 {
problem(w, 400, "Enter a valid email address.")
return
}
code, digest, err := newRecoveryCode()
if err != nil {
problem(w, 500, "Could not generate a recovery code")
return
}
hash, err := bcrypt.GenerateFromPassword([]byte(form.Password), bcrypt.DefaultCost)
if err != nil {
problem(w, 500, "Could not process the password")
return
}
// Write the account and profile together. Any failure rolls back both.
tx, err := a.Store.DB.Begin()
if err != nil {
problem(w, 500, "Database unavailable")
return
}
defer tx.Rollback()
result, err := tx.Exec(`INSERT INTO users(username,password_hash,created_at)
        VALUES(?,?,?)
        ON CONFLICT(username) DO NOTHING`,
form.Username, string(hash), time.Now().UTC().Format(time.RFC3339Nano))
if err != nil {
problem(w, 500, "Could not register account")
return
}
count, _ := result.RowsAffected()
if count != 1 {
problem(w, 409, "Username already taken")
return
}
userID, err := result.LastInsertId()
if err != nil {
problem(w, 500, "Could not register account")
return
}
// The profile's UNIQUE COLLATE NOCASE constraint also protects concurrent registrations.
result, err = tx.Exec(`INSERT INTO profiles(user_id,name,email) VALUES(?,?,?)
ON CONFLICT(email) DO NOTHING`, userID, form.Name, form.Email)
if err != nil {
problem(w, 500, "Could not register account")
return
}
if count, _ := result.RowsAffected(); count == 0 {
problem(w, 409, "Email address already in use")
return // The transaction rolls back the username as well.
}
_, err = tx.Exec("INSERT INTO recovery_codes(user_id,digest) VALUES(?,?)", userID, digest)
if err != nil || tx.Commit() != nil {
problem(w, 500, "Could not register account")
return
}
respond(w, 201, map[string]string{"recovery_code": code})
}
