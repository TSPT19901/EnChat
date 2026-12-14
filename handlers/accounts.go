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

// Register a new account.
func (a *App) register(w http.ResponseWriter, r *http.Request) {
	var form struct {
		Name     string
		Username string
		Email    string
		Password string
	}

	if !sameOrigin(r) || readBody(w, r, &form) != nil {
		problem(w, 400, "Invalid request")
		return
	}

	// Validate username and password.
	form.Username = strings.TrimSpace(form.Username)

	if !usernameRule.MatchString(form.Username) ||
		len(form.Password) < 8 ||
		len(form.Password) > 72 {

		problem(w, 400,
			"Use 3-24 letters, numbers or underscores for your username and an 8-72 byte password.")
		return
	}

	// Validate display name.
	form.Name = strings.TrimSpace(form.Name)

	if form.Name == "" || utf8.RuneCountInString(form.Name) > 80 {
		problem(w, 400, "Enter a display name of 1-80 characters.")
		return
	}

	// Validate email and convert it to lowercase.
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))

	address, err := mail.ParseAddress(form.Email)

	if err != nil ||
		address.Address != form.Email ||
		len(form.Email) > 254 {

		problem(w, 400, "Enter a valid email address.")
		return
	}

	// Hash the password using bcrypt.
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(form.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		problem(w, 500, "Could not process the password")
		return
	}

	// Start a database transaction.
	tx, err := a.Store.DB.Begin()

	if err != nil {
		problem(w, 500, "Database unavailable")
		return
	}

	defer tx.Rollback()

	// Save the username and password hash.
	result, err := tx.Exec(`
        INSERT INTO users(username, password_hash, created_at)
        VALUES (?, ?, ?)
        ON CONFLICT(username) DO NOTHING
    `,
		form.Username,
		string(hash),
		time.Now().UTC().Format(time.RFC3339Nano),
	)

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

	// Save the display name and unique email.
	result, err = tx.Exec(`
        INSERT INTO profiles(user_id, name, email)
        VALUES (?, ?, ?)
        ON CONFLICT(email) DO NOTHING
    `, userID, form.Name, form.Email)

	if err != nil {
		problem(w, 500, "Could not register account")
		return
	}

	if count, _ := result.RowsAffected(); count == 0 {
		problem(w, 409, "Email address already in use")
		return
	}

	// Save both database changes permanently.
	if err := tx.Commit(); err != nil {
		problem(w, 500, "Could not register account")
		return
	}

	respond(w, 201, map[string]string{
		"message": "Account created",
	})
}
