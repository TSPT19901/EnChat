package database

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			display_name TEXT NOT NULL,
			username TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL COLLATE NOCASE UNIQUE,
			password_hash TEXT NOT NULL
		)
	`)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateUser(ctx context.Context, db *sql.DB, name, username, email, hash string) (bool, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO users (display_name, username, email, password_hash)
		VALUES (?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`, name, username, email, hash)
	if err != nil {
		return false, err
	}

	rows, err := result.RowsAffected()
	return rows == 1, err
}
