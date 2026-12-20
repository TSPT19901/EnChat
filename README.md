# EnChat | Pushes 6–8

A local Go chat project with accounts, recovery codes, contacts, encrypted message history and live presence.

## Run on Windows

Use Go 1.23 or newer. Open PowerShell in the EnChat folder containing go.mod. For an upgrade, stop the Push 5 server first. Keep your existing .local folder private. Back it up before upgrading. The server adds the messages table to the existing .local/simplified.db on startup. Keep the same ENCHAT_DB_PATH if you previously set one.

```powershell
go mod download
go test -count=1 ./...
go vet ./...
go run .
```

Open http://127.0.0.1:8080 and refresh with Ctrl+F5. These commands also work on macOS and Linux. The local HTTP mode uses unencrypted loopback traffic. Stop the server with Ctrl+C before changing mode.

## HTTPS and secure WebSocket demo

In PowerShell, create the self-signed certificate once, then start the server with both paths set.

```powershell
if (!(Test-Path .local/localhost.crt) -and !(Test-Path .local/localhost.key)) {
    go run ./tools/certgen
}
$env:ENCHAT_TLS_CERT = ".local/localhost.crt"
$env:ENCHAT_TLS_KEY = ".local/localhost.key"
go run .
```

Open https://127.0.0.1:8080 in two browser profiles. A self-signed certificate can trigger a trust warning. Use only your own local certificate for this demo. Open a fresh terminal to return to HTTP. On macOS/Linux, run the generator once, then use the following command.

```bash
ENCHAT_TLS_CERT=.local/localhost.crt ENCHAT_TLS_KEY=.local/localhost.key go run .
```

## Demo in three steps

1. Sign in as Alice in a normal window and as Bob in a private window. Use **Find users** to add Bob if needed. Choose **Contacts**, click Bob and send a message. Bob can reply from **Chats**.
2. Open a second Bob tab in the same private window. Close one tab and check that Alice still sees Bob online. Close the last tab and check for Offline. A lost connection can take up to about 90 seconds to expire.
3. Refresh and reopen the chat. The server loads up to 100 recent messages. Run `go test -v -count=1 ./crypto` to see how a fresh nonce changes the encrypted output. See [the message walkthrough](docs/PROJECT_GUIDE.md) and [test checklist](docs/TEST_CHECKLIST.md).

## What to explain

- Push 6 uses AES-256-GCM on the Go server. In crypto/aes.go, Seal encrypts and authenticates the text. Open checks it before returning plaintext. Sender and receiver IDs are authenticated. IDs and timestamps remain visible.
- Push 7 uses WebSockets for live messages and presence. handlers/hub.go tracks all tabs for each account. handlers/chat.go saves the encrypted copy before sending readable text to both participants.
- Push 8 adds HTTPS/WSS and integration tests. HTTPS protects traffic. The server can read messages, so this is not end-to-end encryption.

The first run generates .local/aes.key unless ENCHAT_KEY_HEX is supplied. Keep the matching key and database backed up privately and out of Git. Changing or losing the key makes existing history unreadable. Password resets do not replace this server key. Never share your recovery code.

Inspect saved messages with this SQLite query.

```sql
SELECT id, sender_id, receiver_id, hex(nonce), hex(ciphertext)
FROM messages ORDER BY id DESC LIMIT 5;
```

Use test accounts for this classroom project. It has no email service and is intended for local demonstration.
