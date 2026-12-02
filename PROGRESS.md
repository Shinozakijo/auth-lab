# Progress

Update this file at the end of every session so any machine can pick up where we left off.

## Current status

- Current phase: **0 – Go basics**
- Last done:
  - Step 1: `go mod init` (module `github.com/Shinozakijo/auth-lab/backend`)
  - Step 2 (partly): `backend/cmd/server/main.go` exists and runs, but still prints the placeholder `TODO: print a message`
  - Dev environment: Go runs in **WSL2 Ubuntu** (see "Environment" below)
- Next step: finish Step 2 (print your own message, try `go build`, trigger an unused-import error), then Step 3: hello HTTP server with `net/http`

## Environment (IMPORTANT)

- Work in **WSL2 Ubuntu** at `~/auth-lab`, not in the Windows copy at `D:\Projects\GO101\auth-lab`.
- Why: on the company Windows 11 machine, **Smart App Control** blocks every unsigned `.exe` that Go builds
  (`go run`, `go test`, `go build` + run all fail with "An Application Control policy has blocked this file").
  Linux binaries in WSL are not affected. Do not disable Smart App Control: it is irreversible and this is a company machine.
- Go: `golang-1.26-go` from apt, at `/usr/lib/go-1.26/bin` (on `PATH` via `~/.bashrc`).
  `go.mod` says `go 1.27.0`, so Go downloads the 1.27.0 toolchain automatically.
- Git/GitHub in Ubuntu: identity `Shinozakijo`, logged in with `gh auth login` (HTTPS).
- Docker (for Postgres later) is installed on Windows and works with WSL2.
- Editor: Zed opens the WSL folder directly (Open Remote Project, WSL).

## Phases

- [ ] Phase 0 – Go basics + Postgres connection
- [ ] Phase 1 – Password login
- [ ] Phase 2 – Session + cookie
- [ ] Phase 3 – JWT / API keys (then React login page)
- [ ] Phase 4 – OTP, magic link, TOTP, MFA
- [ ] Phase 5 – OAuth2 / OIDC
- [ ] Phase 6 – Passkeys / WebAuthn

## Notes / things I learned

(add short notes here, longer ones in `docs/`)

- `go.mod` is the `package.json` of Go; `go.sum` is the lockfile. Dependencies live in a shared cache (`~/go/pkg/mod`), not in a project folder.
- A Go program is `package main` with `func main()`. Unused imports are a compile error, not a lint warning.
- Go needs a native executable, so OS-level code signing policies (like Smart App Control) matter. Node/Python do not hit this because their interpreters are already signed.
