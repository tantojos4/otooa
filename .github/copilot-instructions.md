# Copilot Instructions — otooa

This repo implements an OIDC / OAuth 2.0 authorization server in Go (see `AGENTS.md`). These instructions are focused, actionable and repo-specific so an AI assistant can be immediately productive.

## Quick Start

- Read `AGENTS.md` first — it contains the system architecture, DB schema, and migration examples (the authoritative source).
- Module: `github.com/tantojos4/otooa` (see `go.mod`). Go version is 1.25.3.
- Typical dev loop:
  - Start DB (Postgres) and Redis using Docker (or Docker Compose) matching the example in `AGENTS.md`.
  - Build: `go build ./...`
  - Run: `go run ./cmd/server` (or `go run ./cmd/<service>` if multiple entry points are added)
  - Test: `go test ./... -v`

## Architecture & Layers

- Follow the layered approach described in `AGENTS.md`: `cmd/` entrypoints, `internal/` packages for business logic, `internal/handlers` (HTTP handlers), `internal/services` (business), and `internal/repository` (DB).
- Data model: `users`, `clients`, `authorization_codes`, `access_tokens`, `refresh_tokens`, `sessions`. Use UUID primary keys, JSONB `metadata`, arrays for `redirect_uris`, and `created_at`/`updated_at` timestamps.
- HTTP endpoints to implement or extend: `/authorize`, `/token`, `/userinfo`, `/introspect`, `/revoke`, `/.well-known/openid-configuration`, `/.well-known/jwks.json`.

## Project Conventions (apply in new code)

- Package layout: use `internal/` for everything that isn't a public API.
- Repositories: define an interface in `internal/repository` and a Postgres implementation in `internal/repository/postgres`.
- Context: all public functions accept `context.Context` as the first parameter.
- Errors: return wrapped errors (`%w`) and map to OAuth error types in handlers.
- DB: prefer parameterized queries or a managed ORM (e.g., `gorm`) and avoid raw query string concatenation.
- UUIDs: use Postgres' `gen_random_uuid()` (extension) and also `github.com/google/uuid` on the Go side.

## Security & Secrets

- Do not hardcode secrets (client secrets, database passwords). Read them from `os.Getenv` or a config library such as `github.com/spf13/viper`.
- Use strong password hashing: `bcrypt` or `argon2` (no MD5/SHA1).
- Use `github.com/golang-jwt/jwt/v5` for ID token creation and validation. Keep private keys / symmetric secrets out of the repo and in the environment/secret store.
- When implementing endpoints that accept external callback URLs or redirect URIs, validate hosts/ports to prevent SSRF.

## Database & Migrations

- Use migration tooling (e.g., `migrate` or `goose`). Store migrations in `migrations/` and reference the SQL shown in `AGENTS.md`.
- Ensure the Postgres `pgcrypto` or `pgcrypto`/`pgcrypto` extension for `gen_random_uuid()` is enabled in migrations.
- For tests, prefer `pgx` and `dockertest` or `sqlmock` to run deterministic unit/integration tests.

## Testing Patterns

- Unit tests: services and business logic should not require DB; use mocks (`go-sqlmock` or interfaces).
- Integration tests: use `dockertest` or a `docker compose` fixture with a Postgres container, ensure migrations are run during test setup.
- Handler tests: use `net/http/httptest` to validate responses and OAuth error responses.

## Adding New Code & PRs

- Tests required: add unit tests for business logic and an integration test for any DB schema changes.
- Follow the existing layering: add DB models + repository method + service method + handler wiring + tests.
- Run `go fmt`, `go vet ./...`, and `go test ./...` locally before opening a PR; CI should enforce the same.

## Common Pitfalls & Guidance

- Use interfaces for repositories; this keeps services decoupled from DB drivers and simplifies testing.
- Avoid global state — wire dependencies explicitly in `cmd/server/main.go`.
- Follow the schema and naming conventions in `AGENTS.md` (e.g., `access_tokens.token` VARCHAR(500)).
- When adding a config or environment variable, document it in `AGENTS.md` and reference it in `README.md`.

## Where to Look First

- `AGENTS.md` — architecture and DB schema
- `go.mod` — module path and Go version
- `cmd/` and `internal/` to find service wiring and handlers (if present)

## Scaffolded baseline (added)

These files were scaffolded to help get a basic server, tests, and DB migrations in place.

- `cmd/server/main.go` — minimal server entrypoint and wiring (health endpoint).
- `internal/handlers/handlers.go` — example HTTP handlers (health/default).
- `internal/handlers/health_test.go` — unit test for health endpoint using `httptest`.
- `internal/services/service.go` — placeholder service layer with repo wiring.
- `internal/repository/repository.go` — repository interface contract.
- `internal/repository/inmemory/inmemory.go` — in-memory repository for local dev/tests.
- `migrations/0001_init.up.sql` — initial Postgres schema from `AGENTS.md`.
- `docker-compose.yml` — dev compose for Postgres and Redis.
- `.env.example` — example environment variables for dev.
- `README.md` — quick start commands and scaffold explanation.

Use these files as a starting point and replace the in-memory repo with a Postgres-backed implementation under `internal/repository/postgres` when you add DB integration.
If anything in this guidance is unclear or you want the file to prioritize other conventions, tell me what to emphasize and I’ll iterate.
