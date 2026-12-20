# EnChat

EnChat is a one-to-one chat application built with Go, SQLite, and WebSockets. You can find people by username, save contacts, see who is online, and exchange messages in real time.

The project demonstrates how a chat server protects message history with **AES-256-GCM**. The server holds the encryption key and can read messages. EnChat does not provide end-to-end encryption.

[Quick start](#quick-start) · [Try a conversation](#try-a-conversation) · [How encryption works](#how-encryption-works) · [HTTPS setup](#https-setup) · [Tests](#tests)

## Quick start

Install [Go 1.23 or newer](https://go.dev/dl/). Open a terminal in the EnChat folder that contains `go.mod` and `main.go`. The first run needs internet access to download dependencies. SQLite runs inside the application, so there is no separate database server to install.

Run these commands in Windows PowerShell, macOS Terminal, or a Linux shell.

```sh
go version
go mod download
go run .
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080). Keep the terminal open while chatting. Press **Ctrl+C** to stop the server.

On first startup, EnChat creates the database and a private encryption key in `.local/`. The default HTTP mode is for local testing on the same computer. Use [HTTPS setup](#https-setup) to demonstrate encrypted network traffic.

## Try a conversation

1. **Create two accounts.** Open a normal browser window for Alice and a private window for Bob. Register each account with a display name, username, email, and password. Save each recovery code privately.
2. **Sign in.** Use Alice's username in the normal window and Bob's email in the private window. Separate windows with different cookie stores let both users stay signed in.
3. **Save a contact.** As Alice, select **Find users**, search for Bob's username, and choose **+ Add**. This saves Bob to Alice's contact list. Bob can reply without adding Alice first.
4. **Send a message.** Select Bob in **Contacts** and send a message. As Bob, open **Chats**, select Alice, and reply. Refresh either window and reopen the conversation to load the latest 100 messages.
5. **Check online status.** Open a second EnChat tab in Bob's private window. Close one of Bob's tabs. Alice should still see **Online**. Close Bob's last tab and watch the status change to **Offline**. An interrupted connection can take up to about 90 seconds to time out.

## Accounts and password recovery

- Usernames are unique and case-sensitive. Email addresses are unique regardless of capitalization. EnChat uses email for sign-in and sends no verification or reset emails.
- Passwords are hashed with bcrypt. A login session lasts up to seven days. The browser receives an HTTP-only session cookie, and SQLite stores a SHA-256 hash of the session token.
- To reset a password, select **Forgot password?** and enter your username, recovery code, and new password. A successful reset signs you out everywhere and replaces the old recovery code. **Save the replacement code before leaving the page.**
- If you lose both your password and your recovery code, the app has no self-service way to restore access.

## How encryption works

### Sending a message

1. The browser sends the message and recipient ID over a WebSocket. The Go server identifies the sender from the active session and checks that the two users have a contact relationship.
2. The server generates a fresh 12-byte random value called a **nonce**. AES-256-GCM uses the nonce and a 32-byte server key to encrypt the message. The sender and recipient IDs are included as additional authenticated data.
3. SQLite stores the nonce and ciphertext. The ciphertext includes a 16-byte authentication tag. Participant IDs and timestamps remain visible in the database.
4. After the database write succeeds, the server delivers the readable message to both participants' connected tabs. When HTTPS is enabled, secure WebSockets (WSS) protect the message in transit.

### Reading history

The server retrieves the conversation and calls `Open` with the stored nonce, ciphertext, and original sender and recipient IDs. It returns readable text only if authentication succeeds. Changing the ciphertext or substituting a different participant ID causes the check to fail.

To inspect a stored message, open `.local/simplified.db` in a SQLite viewer and run this query.

```sql
SELECT id, sender_id, receiver_id, created_at,
       hex(nonce) AS nonce_hex,
       hex(ciphertext) AS ciphertext_and_tag_hex
FROM messages
ORDER BY id DESC
LIMIT 5;
```

Try sending the same text twice. The two rows should have different nonces and encrypted values. Reopen the conversation to see both messages as readable text.

## HTTPS setup

Stop the running server first. The included certificate generator creates a self-signed certificate for local testing. Run it only when you need a new certificate and neither file exists.

### Windows PowerShell

```powershell
if (!(Test-Path .local/localhost.crt) -and !(Test-Path .local/localhost.key)) {
    go run ./tools/certgen
}
$env:ENCHAT_TLS_CERT = ".local/localhost.crt"
$env:ENCHAT_TLS_KEY = ".local/localhost.key"
go run .
```

### macOS and Linux

```sh
if [ ! -e .local/localhost.crt ] && [ ! -e .local/localhost.key ]; then
    go run ./tools/certgen
fi
ENCHAT_TLS_CERT=.local/localhost.crt ENCHAT_TLS_KEY=.local/localhost.key go run .
```

Open [https://127.0.0.1:8080](https://127.0.0.1:8080). The browser may warn that the local certificate is self-signed. EnChat automatically uses WSS when the page loads over HTTPS. To return to HTTP, stop the server and run `go run .` in a fresh terminal with both TLS variables unset.

## Configuration and private files

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `ENCHAT_ADDR` | `127.0.0.1:8080` | Address and port for the Go server |
| `ENCHAT_DB_PATH` | `.local/simplified.db` | SQLite database containing accounts, contacts, sessions, and message history |
| `ENCHAT_KEY_HEX` | Key from `.local/aes.key` | Optional 64-character hexadecimal key that overrides the local AES key file |
| `ENCHAT_TLS_CERT` | Unset | Path to the HTTPS certificate |
| `ENCHAT_TLS_KEY` | Unset | Path to the HTTPS private key |

**Keep the database and its matching AES key backed up privately.** Losing the key makes existing message history unreadable. A password reset does not replace the server key. Keep `.local/`, private keys, recovery codes, and credentials out of Git.

## Tests

Run these commands from the project folder.

```sh
go test -count=1 ./...
go vet ./...
```

For a closer look at encryption and live messaging, run the focused tests.

```sh
go test -v -count=1 ./crypto
go test -v -count=1 -run TestFullChatFlowOverWSS ./handlers
```

The encryption tests demonstrate nonce generation, decryption, and tamper detection. The chat integration test uses a temporary database and a local TLS server to check message delivery, access control, multiple tabs, and password recovery.

## Code guide

| File | What to look for |
| --- | --- |
| [main.go](main.go) | Server startup, encryption key loading, and TLS configuration |
| [crypto/aes.go](crypto/aes.go) | Message encryption with `Seal` and authenticated decryption with `Open` |
| [database/db.go](database/db.go) | SQLite tables and message history queries |
| [handlers/accounts.go](handlers/accounts.go) · [auth.go](handlers/auth.go) · [recovery.go](handlers/recovery.go) | Registration, sign-in, sessions, and password resets |
| [handlers/contacts.go](handlers/contacts.go) | Username search, saved contacts, and recent conversations |
| [handlers/chat.go](handlers/chat.go) | Message validation, encryption, storage, delivery, and history |
| [handlers/socket.go](handlers/socket.go) · [hub.go](handlers/hub.go) | WebSocket connections, heartbeats, and online status across tabs |
| [web/](web/) | HTML pages, CSS, and browser JavaScript |

For a guided demonstration, see the [message walkthrough](docs/PROJECT_GUIDE.md) and [testing checklist](docs/TEST_CHECKLIST.md).

## Scope

EnChat is a university cryptography project designed for local demonstrations with test accounts. Public deployment would require further work on trusted certificates, rate limiting, monitoring, and key management.
