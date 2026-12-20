# EnChat — Two-Member Task Assignment

Suggested responsibilities for a two-person demo.

## Member 1 — You (Go server, WebSocket, encryption)

**Files:** `main.go`, `handlers/chat.go`, `handlers/hub.go`, `handlers/socket.go`, `crypto/aes.go`, `crypto/aes_test.go`, `tools/certgen/main.go`

**Responsibilities:**

- Explain how `main.go` starts the server and configures HTTP vs HTTPS.
- Understand `/ws`, WebSocket routing, user-to-connection mapping and disconnection.
- Demonstrate `EncryptMessage` and `DecryptMessage` with AES-GCM and unique nonce generation.
- Explain how one message is encrypted before saving and delivered to only two participants.
- Demonstrate local HTTPS/WSS with the certificate helper.
- Run encryption tests and review WebSocket integration tests.

## Member 2 — Teammate (frontend, login, database)

**Files:** `handlers/accounts.go`, `handlers/auth.go`, `handlers/recovery.go`, `database/db.go`, `web/index.html`, `web/login.html`, `web/register.html`, `web/style.css`, `web/script.js`

**Responsibilities:**

- Explain the three browser pages and JavaScript `fetch()` requests.
- Understand bcrypt passwords, session tokens and login cookies.
- Explain the three SQLite tables and parameterized queries.
- Show how JavaScript uses the WebSocket and safely displays messages with `textContent`.
- Demonstrate that only conversation participants receive the correct history.
- Run account, history and UI tests.

## Shared responsibilities

Both members should review code, use GitHub branches, perform integration tests, prepare `README.md` and the final presentation, and be able to explain **why the app is not end-to-end encrypted**.

## Six-week suggested learning plan

| Week | Member 1 | Member 2 | Joint checkpoint |
| --- | --- | --- | --- |
| 1 | Explore `main.go`, routes and project setup | Explore pages and SQLite schema | Website starts |
| 2 | Understand WebSocket authentication | Understand register/login and sessions | Two users log in |
| 3 | Test one-to-one routing and disconnects | Test chat JavaScript and interface | Two-browser live chat |
| 4 | Study AES-GCM and run encryption tests | Study encrypted message records and history | DB has ciphertext, messages are readable in UI |
| 5 | Configure WSS/TLS and review security | Test authorization and polish UI | Entire flow works over HTTPS/WSS |
| 6 | Integration tests and bug fixes | Documentation and browser tests | Report and live class demo |

## GitHub branch examples

- Member 1: `feature/chat-encryption`
- Member 2: `feature/frontend-auth`

Review each other's changes before merging. **Never commit `.local/`, AES keys, session cookies, real passwords or private chat messages.**

## Upgrade responsibilities
Member 1 handles WebSocket session revocation, contact checks and the encryption demonstration. Member 2 handles account forms, recovery codes, contact search and the responsive inbox. Both test password recovery, existing accounts and delivery between two browsers.
