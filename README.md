# EnChat

EnChat is a Go project for demonstrating encrypted messaging.

## Current features

- Account registration
- Username or email login
- Password hashing with bcrypt
- SQLite database
- Session management
- Logout

## Requirements

Go 1.23 or newer.

## Run locally

Open PowerShell in the EnChat folder.

```powershell
go mod download
go test ./...
go run .
```

Open the registration page.

http://127.0.0.1:8080/register.html

Open the login page.

http://127.0.0.1:8080/login.html

## Database

SQLite automatically creates .local/simplified.db.

Keep the .local directory private.

## Testing

1. Register a new account.
2. Log in using the username.
3. Refresh the browser.
4. Log out.
5. Log in using the email.
6. Check that duplicate usernames and emails are rejected.
