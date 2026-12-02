# auth-lab

Learning project: implement **every common login/authentication method** in Go, one phase at a time, in a single repo.

## About the learner

- Experienced with Node.js/Express, **brand new to Go**.
- Wants deep understanding, not just working code.
- Works on two machines; git is the source of truth. Read `PROGRESS.md` at the start of every session.

## Teaching rules (IMPORTANT)

- **Explain in Thai.** Code, identifiers, comments, commit messages stay in English.
- **The learner writes the code.** Explain the concept, show a small skeleton or a short example, then let the learner implement. Review and correct afterwards. Do not dump a full solution unless asked.
- When introducing a Go concept, compare with the Node.js equivalent (e.g. `http.Handler` vs Express middleware, `error` return vs try/catch, goroutine vs async/await, `context.Context`).
- One small step at a time. After each step: run it (`go run`, `go test`, `curl`) and confirm it works.
- Explain **why** a security choice is made (e.g. why bcrypt/argon2, why constant-time compare, why HttpOnly cookies), including the attack it prevents.
- Write tests as we go (`go test ./...`), table-driven where natural.
- At the end of each phase: update `PROGRESS.md`, commit, and `git tag phase-N`.

## Stack

- Go 1.22+ with standard library `net/http` (method+path routing like `GET /users/{id}`), no web framework at first.
- PostgreSQL 16 via `docker-compose.yml`, driver `pgx`. Migrations with `golang-migrate` or plain SQL files. Consider `sqlc` later.
- Frontend: React (single login page), **only after phase 3**. Backend is API-first.
- Config via environment variables (`.env` is git-ignored; `.env.example` is committed).

## Layout

```
auth-lab/
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── password/   # phase 1
│   │   ├── session/    # phase 2
│   │   ├── jwt/        # phase 3
│   │   ├── otp/        # phase 4
│   │   ├── oauth/      # phase 5
│   │   └── webauthn/   # phase 6
│   └── migrations/
├── frontend/           # React, later
├── docs/               # notes written while learning
├── docker-compose.yml
├── PROGRESS.md
└── CLAUDE.md
```

## Roadmap

- **Phase 0 – Go basics:** install Go, modules, `go run/build/test`, hello HTTP server, JSON encode/decode, errors, structs/interfaces, `context`. Connect to Postgres.
- **Phase 1 – Password login:** register/login, hashing (argon2id or bcrypt), validation, constant-time compare, rate limiting and lockout, email verification, forgot/reset password.
- **Phase 2 – Session + cookie:** server-side sessions in Postgres, cookie flags (HttpOnly, Secure, SameSite), CSRF, logout, "log out all devices".
- **Phase 3 – JWT:** access + refresh tokens, rotation, revocation, signing algorithms (HS256 vs RS256/EdDSA), pitfalls. Also API keys and HTTP Basic/Bearer. Start the React login page after this phase.
- **Phase 4 – OTP & MFA:** email OTP, magic link, SMS OTP (mock provider), TOTP (RFC 6238, implement by hand once), recovery codes, step-up auth.
- **Phase 5 – OAuth2 / OIDC:** Authorization Code + PKCE, "Login with Google/GitHub", account linking, then Device Code flow and Client Credentials. Optional: SAML/LDAP overview.
- **Phase 6 – Passkeys / WebAuthn:** registration and authentication ceremonies, challenge handling, storing credentials. Optional: QR code login, mTLS/HMAC.

## Conventions

- Format with `gofmt`; vet with `go vet ./...`.
- Never commit secrets. Never log passwords, tokens, or OTPs.
- Error messages for login must not reveal whether the account exists.
- Commit small and often, imperative English messages.
