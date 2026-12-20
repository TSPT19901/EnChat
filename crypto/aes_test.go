package crypto

import (
    "bytes"
    "crypto/rand"
    "testing"
)

// A new key is generated for every test. No user data is read or written.
func testKey(t *testing.T) []byte {
    t.Helper()
    key := make([]byte, 32)
    if _, err := rand.Read(key); err != nil {
        t.Fatal(err)
    }
    return key
}

// Run go test -v -count=1 ./crypto to see the values change.
func TestMessageFlow(t *testing.T) {
    key := testKey(t)
    const message = "Hello Bob"
    const alice, bob = 1, 2

    t.Log("1. Alice sends:", message)
    nonce, ciphertext, err := EncryptMessage(key, message, alice, bob)
    if err != nil {
        t.Fatal(err)
    }
    t.Logf("2. Nonce (%d bytes): %x", len(nonce), nonce)
    t.Logf("3. Ciphertext including the authentication tag: %x", ciphertext)
    if len(nonce) != 12 || len(ciphertext) != len(message)+16 {
        t.Fatal("unexpected nonce or tag length")
    }
    if bytes.Contains(ciphertext, []byte(message)) {
        t.Fatal("readable message in ciphertext")
    }

    result, err := DecryptMessage(key, nonce, ciphertext, alice, bob)
    if err != nil || result != message {
        t.Fatal("could not read original message", err)
    }
    t.Log("4. Go decrypts the saved copy:", result)

    nextNonce, nextText, err := EncryptMessage(key, message, alice, bob)
    if err != nil {
        t.Fatal(err)
    }
    if bytes.Equal(nonce, nextNonce) || bytes.Equal(ciphertext, nextText) {
        t.Fatal("a repeated message must use a fresh nonce")
    }
    t.Logf("5. Same text, new nonce: %x", nextNonce)
    t.Logf("   New ciphertext and tag: %x", nextText)
}

func TestRejectChanges(t *testing.T) {
    key := testKey(t)
    nonce, ciphertext, err := EncryptMessage(key, "Hello Bob", 1, 2)
    if err != nil {
        t.Fatal(err)
    }

    // Each case changes one input. The server must release no plaintext.
    check := func(name string, k, n, c []byte, sender, receiver int64) {
        t.Helper()
        text, err := DecryptMessage(k, n, c, sender, receiver)
        if err == nil || text != "" {
            t.Fatalf("accepted %s", name)
        }
        t.Log("Rejected", name)
    }
    check("wrong key", testKey(t), nonce, ciphertext, 1, 2)
    check("swapped participants", key, nonce, ciphertext, 2, 1)
    check("wrong recipient", key, nonce, ciphertext, 1, 3)
    check("short nonce", key, nonce[:5], ciphertext, 1, 2)
    changedNonce := bytes.Clone(nonce)
    changedNonce[0] ^= 1
    check("changed nonce", key, changedNonce, ciphertext, 1, 2)
    check("missing tag", key, nonce, ciphertext[:len(ciphertext)-16], 1, 2)
    ciphertext[0] ^= 1
    check("changed ciphertext", key, nonce, ciphertext, 1, 2)
    if _, _, err := EncryptMessage(key[:16], "Hello Bob", 1, 2); err == nil {
        t.Fatal("accepted a short key")
    }
}
