# Postgres storage — implementation guide

This package contains a minimal skeleton to implement `op.Storage` (Zitadel's OIDC "op" package) using Postgres as the backing store and `pgx` for pooling.

Files:

- `pgx.go` — connection pooling and `NewPostgresStorage(ctx, dsn)` constructor.
- `storage.go` — skeleton method signatures for the most important `op.Storage` methods. These currently return `ErrNotImplemented` and should be implemented to map to the DB migrations.

Schema & migrations:

- See `migrations/0001_init.up.sql` for users/clients/tokens/sessions (existing) and `migrations/0002_signing_keys_and_auth_requests.up.sql` for JWKs and serialized auth_request state.

Implementation tips:

1. Use `pgx`/`pgxpool` for pooled connections — `pgxpool` is configured in `pgx.go`.
2. Prefer parameterized queries and transactions for multi-step operations (create tokens + create refresh token, etc.).
3. Maintain the schema alignment: `auth_requests` stores serialized `AuthRequest` objects — helpful for storing transient state separate from auth codes.
4. Implement `SigningKey` and `KeySet` to support `op`'s JWKS exposure (`/keys`) and signing key rotation.
5. Implement `CreateAccessAndRefreshTokens` to create both tokens in a transaction and support opaque or JWT refresh tokens depending on feature selection.
6. Add the optional methods for `ClientCredentialsStorage`, `TokenExchangeStorage`, and `DeviceAuthorizationStorage` only if those features are enabled; use separate migrations for `device_authorization` if needed.

Testing:

- Use `dockertest` or `migrate` to run migrations in CI; run tests against an ephemeral Postgres instance.
- Prefer `pgx` and `sqlmock` for unit testing logic without starting Postgres where appropriate.
