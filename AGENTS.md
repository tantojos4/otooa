# Agents Documentation

## Project Overview

OIDC (OpenID Connect) and OAuth 2.0 Authorization Server implementation using Golang.

## Agents

### 1. Architecture Agent

**Responsibility**: Design and maintain the overall system architecture

**Tasks**:

- Define the project structure and layering (handler, service, repository)
- Design database schema for users, clients, tokens, and sessions
- Plan the authentication and authorization flow
- Define API endpoints and their specifications
- Create system diagrams and documentation

**Key Decisions**:

- Choosing between monolithic or microservice architecture
- Database selection (PostgreSQL, MySQL, or MongoDB)
- Token storage strategy (in-memory, Redis, or database)
- Session management approach

### 2. Security Agent

**Responsibility**: Implement security best practices and compliance

**Tasks**:

- Implement OAuth 2.0 grant types (Authorization Code, Client Credentials, Refresh Token, etc.)
- Implement OIDC flows (Authentication Request, Token Exchange, UserInfo endpoint)
- Handle password hashing and encryption (bcrypt, argon2)
- Implement JWT token generation and validation
- Add PKCE (Proof Key for Code Exchange) support
- Implement rate limiting and brute force protection
- Add CORS and security headers
- Handle token revocation and blacklisting

**Key Standards**:

- RFC 6749 (OAuth 2.0)
- RFC 7636 (PKCE)
- OpenID Connect Core 1.0
- JWT (RFC 7519)

### 3. Database Agent (PostgreSQL)

**Responsibility**: Design and implement data persistence layer using PostgreSQL

**Tasks**:

- Create PostgreSQL database migrations
- Implement repository pattern for data access
- Design tables: users, clients, authorization_codes, access_tokens, refresh_tokens, sessions
- Optimize queries and indexes (B-tree, Hash indexes)
- Implement PostgreSQL connection pooling
- Handle database transactions with proper isolation levels
- Use PostgreSQL-specific features (JSONB for metadata, UUID type)
- Implement efficient token cleanup with partitioning

**PostgreSQL Schema**:

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email_verified BOOLEAN DEFAULT FALSE,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Clients table (OAuth2 applications)
CREATE TABLE clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id VARCHAR(255) UNIQUE NOT NULL,
    client_secret VARCHAR(255) NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    redirect_uris TEXT[] NOT NULL,
    grant_types TEXT[] NOT NULL,
    response_types TEXT[] NOT NULL,
    scopes TEXT[] NOT NULL,
    token_endpoint_auth_method VARCHAR(50) DEFAULT 'client_secret_basic',
    is_active BOOLEAN DEFAULT TRUE,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Authorization codes
CREATE TABLE authorization_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(255) UNIQUE NOT NULL,
    client_id UUID REFERENCES clients(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    redirect_uri TEXT NOT NULL,
    scope TEXT,
    code_challenge VARCHAR(255),
    code_challenge_method VARCHAR(10),
    nonce VARCHAR(255),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Access tokens
CREATE TABLE access_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token VARCHAR(500) UNIQUE NOT NULL,
    client_id UUID REFERENCES clients(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    scope TEXT,
    token_type VARCHAR(50) DEFAULT 'Bearer',
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    revoked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Refresh tokens
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token VARCHAR(500) UNIQUE NOT NULL,
    client_id UUID REFERENCES clients(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    scope TEXT,
    access_token_id UUID REFERENCES access_tokens(id) ON DELETE CASCADE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    revoked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Sessions (for tracking user sessions)
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id VARCHAR(255) UNIQUE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    data JSONB,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_clients_client_id ON clients(client_id);
CREATE INDEX idx_auth_codes_code ON authorization_codes(code);
CREATE INDEX idx_auth_codes_expires_at ON authorization_codes(expires_at);
CREATE INDEX idx_access_tokens_token ON access_tokens(token);
CREATE INDEX idx_access_tokens_expires_at ON access_tokens(expires_at);
CREATE INDEX idx_refresh_tokens_token ON refresh_tokens(token);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
CREATE INDEX idx_sessions_session_id ON sessions(session_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

-- Function to auto-update updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_clients_updated_at BEFORE UPDATE ON clients
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_sessions_updated_at BEFORE UPDATE ON sessions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

**PostgreSQL-Specific Features**:

- UUID type for primary keys with `gen_random_uuid()`
- JSONB for flexible metadata storage
- Array types for redirect_uris, grant_types, scopes
- Timestamp with time zone for proper datetime handling
- Triggers for automatic updated_at timestamps
- Foreign key constraints with cascade deletes
- Partial indexes for better query performance

### 4. API Agent

**Responsibility**: Implement HTTP handlers and routing

**Tasks**:

- Implement authorization endpoint (`/authorize`)
- Implement token endpoint (`/token`)
- Implement UserInfo endpoint (`/userinfo`)
- Implement token introspection endpoint (`/introspect`)
- Implement token revocation endpoint (`/revoke`)
- Implement OIDC discovery endpoint (`/.well-known/openid-configuration`)
- Implement JWKS endpoint (`/.well-known/jwks.json`)
- Add request validation and error handling
- Implement proper HTTP status codes and error responses

### 5. Testing Agent

**Responsibility**: Ensure code quality through comprehensive testing

**Tasks**:

- Write unit tests for all business logic
- Write integration tests for API endpoints
- Test OAuth 2.0 flows end-to-end
- Test OIDC flows and ID token generation
- Test security scenarios (invalid tokens, expired codes, etc.)
- Implement test fixtures and mocks
- Set up continuous integration

**Test Coverage Goals**:

- Business logic: 90%+
- API handlers: 85%+
- Security functions: 95%+

### 6. Documentation Agent

**Responsibility**: Create and maintain project documentation

**Tasks**:

- Write README.md with setup instructions
- Document API endpoints with examples
- Create configuration guide
- Document supported grant types and flows
- Write client integration guide
- Create deployment guide
- Document environment variables

### 7. DevOps Agent

**Responsibility**: Handle deployment and infrastructure

**Tasks**:

- Create Dockerfile for containerization
- Set up docker-compose for local development
- Configure environment variables
- Set up logging and monitoring
- Implement health check endpoints
- Create deployment scripts
- Set up CI/CD pipeline

## Communication Flow

```
User Request → API Agent → Security Agent → Database Agent
                              ↓
                        Architecture Agent (validates design)
                              ↓
                        Testing Agent (validates functionality)
```

## Implementation Phases

### Phase 1: Foundation

- Architecture Agent: Define project structure
- Database Agent: Set up PostgreSQL database and connection
- Database Agent: Create schema and migrations
- API Agent: Set up basic routing

### Phase 2: Core OAuth 2.0

- Security Agent: Implement Authorization Code flow
- Security Agent: Implement token generation
- API Agent: Implement /authorize and /token endpoints

### Phase 3: OIDC Implementation

- Security Agent: Implement ID token generation
- API Agent: Implement /userinfo endpoint
- API Agent: Implement discovery endpoint

### Phase 4: Advanced Features

- Security Agent: Implement refresh tokens
- Security Agent: Implement PKCE
- Security Agent: Add token revocation

### Phase 5: Testing & Documentation

- Testing Agent: Comprehensive test suite
- Documentation Agent: Complete documentation
- DevOps Agent: Deployment setup

## Key Libraries (Golang)

```go
// HTTP Framework (preferred)
"github.com/go-chi/chi/v5" // lightweight, composable router + middleware
// Alternatives: "github.com/gin-gonic/gin" or "github.com/gorilla/mux"

// PostgreSQL Database
"github.com/lib/pq" // PostgreSQL driver
"gorm.io/gorm"
"gorm.io/driver/postgres"
// or
"github.com/jmoiron/sqlx"
"github.com/jackc/pgx/v5" // High-performance PostgreSQL driver

// Database Migrations
"github.com/golang-migrate/migrate/v4"
"github.com/pressly/goose/v3"

// Security
"golang.org/x/crypto/bcrypt"
"github.com/golang-jwt/jwt/v5"
"github.com/zitadel/oidc/v3"

// UUID
"github.com/google/uuid"

// Configuration
"github.com/spf13/viper"

// Redis (optional, for token caching)
"github.com/redis/go-redis/v9"

// Testing
"github.com/stretchr/testify"
"github.com/DATA-DOG/go-sqlmock" // Mock PostgreSQL
```

## Decision: Use Zitadel/oidc (OpenID Connect SDK for Go)

We will implement our OIDC/OpenID Provider using `github.com/zitadel/oidc/v3` as the canonical OIDC SDK for Go. It provides a well-tested, production-ready set of OP helpers and router wiring, example servers, and a clear `Storage` interface to implement for Postgres-backed persistence.

Why Zitadel/oidc:

- Rich OIDC OP features (code, refresh, token exchange, device flow, PKCE, discovery, JWKS, introspection, revocation).
- Certified and well-maintained `op` package with `NewProvider`, `CreateRouter` and `RegisterServer` helpers.
- Example servers in the repo (`/example/server`) that serve as reference.

High-level integration requirements (concrete):

1. Implement `op.Storage` (and required embedded interfaces) under `internal/repository/postgres`:

- Key interfaces: `AuthStorage`, `OPStorage`, `ClientCredentialsStorage`, `DeviceAuthorizationStorage`, `TokenExchangeStorage` and other optional sub-interfaces as needed by the features you enable.
- Map these storage methods to the existing DB tables: `clients` => `GetClientByClientID`, `authorization_codes` + `auth_requests` => `AuthStorage.CreateAuthRequest` + `AuthRequestByCode`, `access_tokens`/`refresh_tokens` => `CreateAccessToken` / `CreateAccessAndRefreshTokens`, `sessions` => `TerminateSession`, and `users` => userinfo mapping (SetUserinfoFromRequest).

2. Extend the DB schema when necessary:

- Add a `signing_keys` (or `jwks`) table for persistent public key / JWK metadata; your provider may use a DB-backed JWK set.
- Add an `auth_requests` table (storing serialized auth requests or request metadata) if you prefer separating request storage from authorization codes.
- Add a `device_authorization` table for device flow support (optional if feature is enabled).

3. Provide a Crypto key and signing key management:

- Provide a 32-byte `CryptoKey` (op.NewAESCrypto) for encryption and a RSA/EC key for signing / JWKS. Use environment/secret store for private keys; do not commit them.
- Implement `Storage.KeySet` and `Storage.SigningKey` functions (or SQL-backed `signing_keys` table) so `op` can expose `/keys` and verify signatures when needed.

4. Provider wiring in `cmd/server`:

- Create the `op.Config` and an `op.Storage` implementation using your `internal/repository/postgres`.
- Instantiate the provider: `provider, err := op.NewProvider(cfg, storage, op.StaticIssuer(issuer), op.WithCrypto(myCrypto))`.
- Register the provider router: `handler := op.CreateRouter(provider)` and mount it into your app's `http.ServeMux`/router.

5. Implement login UI and callback glue:

- `op` redirects to your login endpoint (Client.LoginURL()). Implement `login` and callback to mark an auth request as authorized by calling storage/authorizer or `op` helpers.

6. Keys & JWKS:

- Expose a JWKS endpoint via `provider` default (keys) by implementing KeyProvider/Storage.KeySet.

7. Tests & examples:

- Use `example/server` from Zitadel repo for local example & integration tests.
- Add integration tests using `docker compose` with Postgres + migrations and `pgx`/`dockertest` to run real flows (authorize -> login -> token -> introspect -> userinfo).

Mapping of schema to `op.Storage` methods (example):

- `clients` table -> `GetClientByClientID(ctx, clientID) Client`
- `authorization_codes` / `auth_requests` -> `CreateAuthRequest`, `AuthRequestByID`, `AuthRequestByCode`, `SaveAuthCode`, `DeleteAuthRequest`.
- `access_tokens` -> `CreateAccessToken`, `GetAccessToken` (introspection), optional `revoke` behaviour.
- `refresh_tokens` -> `GetRefreshTokenInfo`, `TokenRequestByRefreshToken`, `CreateAccessAndRefreshTokens`.
- `sessions` -> `TerminateSession`, session management.
- `users` -> set/resolve user claims (`SetUserinfoFromRequest`) and lookup user entities.

Minimal provider wiring (example):

```go
// pseudocode
cfg := &op.Config{ // fill required config }
storage, err := repository.NewPostgresOPStorage(db) // implement op.Storage
provider, err := op.NewProvider(cfg, storage, op.StaticIssuer("https://issuer.example"), op.WithCrypto(op.NewAESCrypto(...)))
handler := op.CreateRouter(provider)
http.ListenAndServe(":8080", handler)
```

Notes and guidance:

- Use `op`'s `Storage` interface as the contract — this keeps `internal/services` decoupled from the provider.
- Keep your database schema aligned to `AGENTS.md`. Add the extra migration files for `signing_keys` and `auth_requests` as needed.
- For testing, use Zitadel's examples as reference — the code in `example/server` demonstrates how the OP is wired and configured.
- The provider's `CreateRouter` handles routing for discovery, token, keys, introspect, etc., but you still need to implement login and consent flows.

If you want, I can scaffold a `internal/repository/postgres/storage.go` file with method signatures to implement `op.Storage` (a skeleton), add migrations for `signing_keys` and `auth_requests`, and wire a basic provider in `cmd/server` using that storage. Let me know and I'll implement the first step.

### Postgres storage skeleton (pgx + chi)

I scaffolded a Postgres-backed storage skeleton to help implementers get started:

- Location: `internal/repository/postgres`
- Implementation: `pgx` connection pooling via `github.com/jackc/pgx/v5/pgxpool` (constructor in `pgx.go`)
- Purpose: a `PostgresStorage` type with method stubs for the `op.Storage` interface (in `storage.go`) using `github.com/zitadel/oidc/v3/pkg/op` & `pkg/oidc` types.
- Migrations: `migrations/0002_signing_keys_and_auth_requests.up.sql` adds `signing_keys` and `auth_requests` tables to support JWKS and serialized authorization-request state.
- HTTP Server: prefer `github.com/go-chi/chi/v5` for routing; `cmd/server/main.go` can be updated to use `chi` when wiring the provider router (optional).

Next steps for implementers:

- Implement the `PostgresStorage` method bodies in `internal/repository/postgres/storage.go`.
- Wire `DRIVER=pgx`/`DATABASE_URL` environment in `cmd/server` to instantiate the storage via `NewPostgresStorage(ctx, dsn)`.
- Implement additional migrations for `device_authorization` and `signing_keys` management as required by the features selected.

## PostgreSQL Configuration

### Connection String Example

```go
// PostgreSQL connection
dsn := "host=localhost user=postgres password=secret dbname=oidc_server port=5432 sslmode=disable TimeZone=UTC"

// With connection pool settings
db, err := sql.Open("postgres", dsn)
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### Docker Compose Setup

```yaml
version: "3.8"
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: oidc_server
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

volumes:
  postgres_data:
```

## Success Metrics

- All OAuth 2.0 grant types working correctly
- OIDC flows compliant with specification
- 85%+ test coverage
- Complete API documentation
- Deployable with Docker
- Response time < 100ms for token operations
