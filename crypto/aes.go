// Package crypto protects message text in the SQLite database.
// The Go server has the secret key and can decrypt stored messages.
package crypto

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "errors"
    "fmt"
)

// EncryptMessage turns a chat message into the two values we save in SQLite.
func EncryptMessage(key []byte, message string, senderID, receiverID int64) ([]byte, []byte, error) {
    // 1. Set up AES-256-GCM with the server's 32-byte key.
    gcm, err := newGCM(key)
    if err != nil {
        return nil, nil, err
    }

    // 2. Generate a fresh random nonce, even if the same text is sent again.
    nonce := make([]byte, gcm.NonceSize())
    _, err = rand.Read(nonce)
    if err != nil {
        return nil, nil, err
    }

    // 3. Seal encrypts the text and appends an authentication tag.
    participants := participantIDs(senderID, receiverID)
    plaintext := []byte(message)
    ciphertext := gcm.Seal(nil, nonce, plaintext, participants)

    return nonce, ciphertext, nil
}

// DecryptMessage checks the authentication tag before returning readable text.
func DecryptMessage(key, nonce, ciphertext []byte, senderID, receiverID int64) (string, error) {
    // 1. Use the same server key.
    gcm, err := newGCM(key)
    if err != nil {
        return "", err
    }

    // 2. Check the saved nonce length before calling Open.
    if len(nonce) != gcm.NonceSize() {
        return "", errors.New("invalid nonce length")
    }

    // 3. Open checks the tag using the original sender and receiver IDs.
    participants := participantIDs(senderID, receiverID)
    plaintext, err := gcm.Open(nil, nonce, ciphertext, participants)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
    if len(key) != 32 {
        return nil, errors.New("AES-256 requires a 32-byte key")
    }
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }
    return cipher.NewGCM(block)
}

// Additional authenticated data (AAD) binds the text to the two IDs.
// For example, a message from user 1 to user 2 uses "1:2" in both functions.
func participantIDs(senderID, receiverID int64) []byte {
    return []byte(fmt.Sprintf("%d:%d", senderID, receiverID))
}
