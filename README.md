# otooa — OIDC / OAuth2 Authorization Server (Scaffold)

This repository implements an OIDC/OAuth2 authorization server in Go. The current project contains a minimal scaffold so contributors and AI agents can start building features (endpoints, DB integration, tests).

Quick start

- Run postgres and redis for local development and integration tests:
  ```pwsh
  docker compose up -d
  ```
- Build the service:
  ```pwsh
  go build ./...
  ```
- Run the server locally (reads PORT env var):
  ```pwsh
  go run ./cmd/server
  ```
- To run with a Postgres database (pgx):
  ```pwsh
  $env:DATABASE_URL = 'postgres://postgres:secret@localhost:5432/oidc_server?sslmode=disable'
  go run ./cmd/server
  ```
- Run the test suite:
  ```pwsh
  go test ./... -v
  ```

Project structure (scaffolded):

- `cmd/server` — entrypoint for the server.
- `internal/handlers` — HTTP handlers and route registration.
- `internal/services` — business logic layer.
- `internal/repository` — repository interfaces and basic in-memory implementation.
- `migrations` — SQL migration files for Postgres.
- `docker-compose.yml` — dev environment for Postgres & Redis.

Contributing

- Follow `AGENTS.md` for architecture and DB schema
- Use `go fmt` and `go vet ./...` before opening a PR.
