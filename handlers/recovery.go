package handlers

import (
    "crypto/rand"
    "crypto/sha256"
    "encoding/base32"
    "net/http"
    "strings"

    "golang.org/x/crypto/bcrypt"
)

func newRecoveryCode() (string, []byte, error) {
    random := make([]byte, 15)
    if _, err := rand.Read(random); err != nil {
        return "", nil, err
    }
    code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(random)
    return code[:6] + "-" + code[6:12] + "-" + code[12:18] + "-" + code[18:], recoveryDigest(code), nil
}

func recoveryDigest(code string) []byte {
    normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
    digest := sha256.Sum256([]byte(normalized))
    return digest[:]
}

// A successful reset replaces the code, changes the password and ends all sessions.
func (a *App) resetPassword(w http.ResponseWriter, r *http.Request) {
    var form struct{ Username, Password, Code string }
    if !sameOrigin(r) || readBody(w, r, &form) != nil {
        problem(w, 400, "Invalid request")
        return
    }
    form.Username = strings.TrimSpace(form.Username)
    if form.Username == "" || len(form.Username) > 32 || len(form.Password) < 8 || len(form.Password) > 72 {
        problem(w, 400, "Use a valid username and an 8-72 byte password.")
        return
    }
    // A code contains four groups of six characters.
    if len(strings.ReplaceAll(strings.TrimSpace(form.Code), "-", "")) != 24 {
        problem(w, 400, "Username or recovery code is incorrect")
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
    tx, err := a.Store.DB.Begin()
    if err != nil {
        problem(w, 500, "Database unavailable")
        return
    }
    defer tx.Rollback()

    // Replace the code only if it matches the account. A used code cannot work again.
    var userID int64
    result, err := tx.Exec(`UPDATE recovery_codes SET digest=?
        WHERE digest=?
        AND user_id=(SELECT id FROM users WHERE username=?)`, digest, recoveryDigest(form.Code), form.Username)
    if err != nil {
        problem(w, 500, "Could not reset password")
        return
    }
    count, _ := result.RowsAffected()
    if count != 1 {
        problem(w, 400, "Username or recovery code is incorrect")
        return
    }
    err = tx.QueryRow("SELECT id FROM users WHERE username=?", form.Username).Scan(&userID)
    if err == nil {
        _, err = tx.Exec("UPDATE users SET password_hash=? WHERE id=?", string(hash), userID)
    }
    if err == nil {
        _, err = tx.Exec("DELETE FROM sessions WHERE user_id=?", userID)
    }
    if err != nil || tx.Commit() != nil {
        problem(w, 500, "Could not reset password")
        return
    }
    a.Hub.CloseUser(userID)
    respond(w, 201, map[string]string{"recovery_code": code})
}
