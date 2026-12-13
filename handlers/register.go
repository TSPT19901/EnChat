package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"enchat/database"

	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

func Register(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid registration form.", http.StatusBadRequest)
			return
		}

		name := strings.TrimSpace(r.PostForm.Get("display_name"))
		username := strings.TrimSpace(r.PostForm.Get("username"))
		email := strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
		password := r.PostForm.Get("password")

		if name == "" || len(name) > 100 {
			http.Error(w, "Enter a display name up to 100 bytes.", http.StatusBadRequest)
			return
		}
		if !usernamePattern.MatchString(username) {
			http.Error(w, "Use 3–32 letters, numbers, or underscores for your username.", http.StatusBadRequest)
			return
		}
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email || len(email) > 254 {
			http.Error(w, "Enter a valid email address.", http.StatusBadRequest)
			return
		}
		if len(password) < 8 || len(password) > 72 {
			http.Error(w, "Use a password between 8 and 72 bytes.", http.StatusBadRequest)
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("Hash password: %v", err)
			http.Error(w, "Could not create the account.", http.StatusInternalServerError)
			return
		}

		created, err := database.CreateUser(r.Context(), db, name, username, email, string(hash))
		if err != nil {
			log.Printf("Create user: %v", err)
			http.Error(w, "Could not create the account.", http.StatusInternalServerError)
			return
		}
		if !created {
			http.Error(w, "This username or email is already taken.", http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "Account created successfully.")
	}
}
