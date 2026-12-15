# EnChat · Push 4

EnChat now supports registration, login by username or email, logout and password resets with single-use recovery codes. This stage runs locally. Chat and message encryption come later.

## Run in Windows PowerShell

Install Go 1.23 or newer. Open the EnChat folder containing go.mod in VS Code and open a PowerShell terminal.

```powershell
go mod download
go test ./...
go vet ./...
go run .
```

Open [EnChat](http://127.0.0.1:8080/). Leave the terminal running. Press Ctrl+C to stop the server. On Linux or macOS the same Go commands work.

By default, SQLite uses .local/simplified.db. Start from the same directory as Push 3. If you set ENCHAT_DB_PATH in Push 3, keep that same setting. The server adds a recovery_codes table on startup. It keeps existing accounts and sessions. A fresh folder starts with a new database.

## Try recovery

1. Register a local test account or log out and sign in with an existing Push 3 account. Save the code privately when shown. The server cannot retrieve the code for you.
2. Open the login page and choose **Forgot password?**. Use the username, the saved code and a different password of 8 to 72 bytes.
3. Save the replacement code. The old code stops working and all previous sessions for that account end. Refresh any other signed-in browser to check.
4. Check that the old password and code fail. Use the new password to log in by username and email.

There is no email service. Losing both the password and the current recovery code prevents self-service recovery. Keep .local private. Never commit codes, keys, databases or credentials.

## How it works

- handlers/accounts.go saves a bcrypt password hash and the digest of a random recovery code during registration.
- handlers/auth.go issues a code on the first successful sign-in for an older account without one.
- handlers/recovery.go checks the username and SHA-256 code digest. One SQLite transaction replaces the digest, changes the password hash and deletes the account's sessions.
- web/account.js handles registration and password reset. web/script.js handles login and logout.
- handlers/accounts_test.go tests the API with a temporary database. Run `go test -v -count=1 ./handlers` for detailed results.

Use test accounts only. This local HTTP demo does not include public hosting or rate limiting.
