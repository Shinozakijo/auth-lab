# auth-lab

A learning project: implementing every common authentication method in Go, phase by phase.

See `CLAUDE.md` for the roadmap and teaching rules, and `PROGRESS.md` for current status.

## Quick start

```bash
# 1. Start PostgreSQL
docker compose up -d

# 2. Check it is healthy
docker compose ps

# 3. Connect (password: authlab_dev_password)
psql "postgres://authlab:authlab_dev_password@localhost:5432/authlab"
```

Backend (after Phase 0 setup):

```bash
cd backend
go run ./cmd/server
```

## Working across two machines

```bash
git pull          # before starting
# ... work ...
git add -A && git commit -m "..." && git push
```

Finish each phase with `git tag phase-N && git push --tags`.

## Suggested .gitignore

```
.env
*.exe
/backend/bin/
node_modules/
```
