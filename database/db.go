// Package database contains SQLite queries.
package database

import (
"database/sql"
"os"
"path/filepath"
"strings"
"time"

_ "modernc.org/sqlite"
)

type Store struct {
DB *sql.DB
}

type User struct {
ID           int64  `json:"id"`
Username     string `json:"username"`
PasswordHash string `json:"-"`
}

// Open the database and create the required tables.
func Open(path string) (*Store, error) {
if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
return nil, err
}

db, err := sql.Open("sqlite", path)
if err != nil {
return nil, err
}

db.SetMaxOpenConns(1)

for _, pragma := range []string{
`PRAGMA foreign_keys = ON`,
`PRAGMA busy_timeout = 5000`,
} {
if _, err = db.Exec(pragma); err != nil {
db.Close()
return nil, err
}
}

schema := []string{
`CREATE TABLE IF NOT EXISTS profiles (
            user_id INTEGER PRIMARY KEY REFERENCES users(id),
            name TEXT NOT NULL,
            email TEXT UNIQUE NOT NULL COLLATE NOCASE
        )`,

`CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            username TEXT NOT NULL UNIQUE,
            password_hash TEXT NOT NULL,
            created_at TEXT NOT NULL
        )`,

`CREATE TABLE IF NOT EXISTS recovery_codes (
            user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
            digest BLOB NOT NULL
        )`,

`CREATE TABLE IF NOT EXISTS sessions (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            token_hash TEXT NOT NULL UNIQUE,
            expires_at INTEGER NOT NULL
        )`,
}

for _, q := range schema {
if _, err := db.Exec(q); err != nil {
db.Close()
return nil, err
}
}

return &Store{DB: db}, nil
}

func (s *Store) Close() error {
return s.DB.Close()
}

// Find an account using its username.
func (s *Store) GetUserByUsername(username string) (User, error) {
var u User

err := s.DB.QueryRow(`
        SELECT id, username, password_hash
        FROM users
        WHERE username = ?
    `, username).Scan(&u.ID, &u.Username, &u.PasswordHash)

return u, err
}

// Find an account using either username or email.
func (s *Store) GetUserForLogin(identifier string) (User, error) {
if !strings.Contains(identifier, "@") {
return s.GetUserByUsername(identifier)
}

var u User

err := s.DB.QueryRow(`
        SELECT u.id, u.username, u.password_hash
        FROM profiles p
        JOIN users u ON u.id = p.user_id
        WHERE p.email = ? COLLATE NOCASE
    `, strings.ToLower(identifier)).
Scan(&u.ID, &u.Username, &u.PasswordHash)

return u, err
}

func (s *Store) LookupSession(tokenHash string) (User, error) {
var u User

err := s.DB.QueryRow(`
        SELECT u.id, u.username
        FROM sessions s
        JOIN users u ON u.id = s.user_id
        JOIN profiles p ON p.user_id = u.id
        WHERE s.token_hash = ?
        AND s.expires_at > ?
    `, tokenHash, time.Now().Unix()).
Scan(&u.ID, &u.Username)

return u, err
}

// Delete a session when the user logs out.
func (s *Store) DeleteSession(tokenHash string) error {
_, err := s.DB.Exec(`
        DELETE FROM sessions
        WHERE token_hash = ?
    `, tokenHash)

return err
}
