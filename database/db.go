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

type Message struct {
    ID         int64
    SenderID   int64
    ReceiverID int64
    Nonce      []byte
    Ciphertext []byte
    CreatedAt  string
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

        `CREATE TABLE IF NOT EXISTS contacts (
            owner INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            peer INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            PRIMARY KEY(owner, peer),
            CHECK(owner <> peer)
        )`,

        `CREATE TABLE IF NOT EXISTS sessions (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            token_hash TEXT NOT NULL UNIQUE,
            expires_at INTEGER NOT NULL
        )`,
        `CREATE TABLE IF NOT EXISTS messages (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            sender_id INTEGER NOT NULL REFERENCES users(id),
            receiver_id INTEGER NOT NULL REFERENCES users(id),
            nonce BLOB NOT NULL,
            ciphertext BLOB NOT NULL,
            created_at TEXT NOT NULL
        )`,
        `CREATE INDEX IF NOT EXISTS idx_messages_pair ON messages(sender_id, receiver_id, id)`,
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

// A contact is saved in one direction: only these owners see the peer's status.
func (s *Store) ContactOwners(peerID int64) ([]int64, error) {
    rows, err := s.DB.Query("SELECT owner FROM contacts WHERE peer = ?", peerID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var owners []int64
    for rows.Next() {
        var id int64
        if err := rows.Scan(&id); err != nil {
            return nil, err
        }
        owners = append(owners, id)
    }
    return owners, rows.Err()
}

func (s *Store) GetUserByID(id int64) (User, error) {
    var u User
    err := s.DB.QueryRow(`SELECT id,username FROM users WHERE id=?`, id).Scan(&u.ID, &u.Username)
    return u, err
}

func (s *Store) SaveMessage(senderID, receiverID int64, nonce, ciphertext []byte) (Message, error) {
    created := time.Now().UTC().Format(time.RFC3339Nano)
    result, err := s.DB.Exec(`INSERT INTO messages(sender_id,receiver_id,nonce,ciphertext,created_at)
        VALUES(?,?,?,?,?)`, senderID, receiverID, nonce, ciphertext, created)
    if err != nil {
        return Message{}, err
    }
    id, err := result.LastInsertId()
    return Message{ID: id, SenderID: senderID, ReceiverID: receiverID,
        Nonce: nonce, Ciphertext: ciphertext, CreatedAt: created}, err
}

// The SQL query itself restricts results to a conversation between the two IDs.
// Only the 100 newest messages are loaded to keep the demo simple.
func (s *Store) MessagesBetween(userID, otherID int64) ([]Message, error) {
    rows, err := s.DB.Query(`SELECT id,sender_id,receiver_id,nonce,ciphertext,created_at FROM (
        SELECT id,sender_id,receiver_id,nonce,ciphertext,created_at FROM messages
        WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?)
        ORDER BY id DESC LIMIT 100
    ) ORDER BY id ASC`, userID, otherID, otherID, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    messages := []Message{}
    for rows.Next() {
        var m Message
        if err := rows.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.Nonce, &m.Ciphertext, &m.CreatedAt); err != nil {
            return nil, err
        }
        messages = append(messages, m)
    }
    return messages, rows.Err()
}

// Either participant may save the other, so the receiver can reply.
func (s *Store) AreContacts(senderID, receiverID int64) (bool, error) {
    var connected bool
    err := s.DB.QueryRow(`SELECT EXISTS(
    SELECT 1 FROM contacts
    WHERE (owner=? AND peer=?) OR (owner=? AND peer=?)
 )`, senderID, receiverID, receiverID, senderID).Scan(&connected)
    return connected, err
}
