# Follow one message from Alice to Bob

## Try it first

In the EnChat folder, run `go test -v -count=1 ./crypto`. Read `TestMessageFlow` and `TestRejectChanges` in `crypto/aes_test.go`. This exercise runs locally with a new temporary key and no database.

| Item | What it means |
| --- | --- |
| Plaintext | Alice’s readable message, for example “Hello Bob” |
| Key | 32 secret bytes held by the server for AES-256 |
| Nonce | A new random 12-byte value for each encryption. Save it with the ciphertext |
| AAD | Additional authenticated data. Alice with ID 1 sending to Bob with ID 2 uses the text `1:2` |
| Ciphertext and tag | Encrypted text followed by the 16-byte authentication tag, stored in one column |

## Sending a live message in Push 7 or 8

1. The browser passes the text and Bob’s ID over an open WebSocket. Go gets Alice’s ID from her session.
2. In `handlers/chat.go`, `sendMessage` checks the text, recipient and contact relationship.
3. `EncryptMessage` in `crypto/aes.go` sets up AES-GCM. It generates a fresh nonce and calls `Seal` with the plaintext and ordered participant IDs.
4. `SaveMessage` in `database/db.go` inserts the nonce and ciphertext. Sender, recipient and timestamp remain visible.
5. Once the insert succeeds, the hub delivers the **original readable text** to connected tabs for Alice and Bob. Live delivery needs no extra database decryption. WSS protects network traffic when HTTPS is enabled.

## Reopening a conversation

The history handler asks `MessagesBetween` for the latest 100 messages involving the signed-in account and the chosen person. For each row, `DecryptMessage` reuses the stored nonce and original sender and receiver IDs. `Open` checks the tag and returns the plaintext only if the check succeeds. Bob opening Alice’s message still uses `1:2`. A reply from Bob uses `2:1`.

## Three questions for your presentation

**Why does the same message encrypt differently?** Each encryption gets a fresh random nonce. The demo prints both results.

**What if a stored message changes?** The authentication check fails. Try the second test to see which changes it detects.

**Can the server read messages?** Yes. The server holds the key and sees the text. This is server-side encryption for storage. It does not provide end-to-end encryption. Keep the database and key backed up privately and keep them out of Git.
