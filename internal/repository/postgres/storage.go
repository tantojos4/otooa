package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

// Note: This is a skeleton implementation listing the key method signatures
// of the `op.Storage` interface. Implement each method to persist and
// retrieve data from the Postgres database using pgx.

// Ensure that if a future compile-time check is added (var _ op.Storage = ...)
// the full interface is implemented — the methods below are a helpful start.

var (
	ErrNotImplemented = errors.New("not implemented")
)

// postgre storage embeds a pool; exported methods should satisfy the op.Storage
// interface over time. For now they return ErrNotImplemented and provide a
// consistent skeleton for implementers.
// PostgresStorage type defined in pgx.go; methods here attach to it.

// New constructor is provided in pgx.go (NewPostgresStorage). This file
// contains method stubs that attach to the PostgresStorage type.

// Health implements a basic pool check for the storage health endpoint.
func (s *PostgresStorage) Health(ctx context.Context) error {
	if s.pool == nil {
		return fmt.Errorf("postgres pool is nil")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.pool.Ping(ctx)
}

// ------------------------ AuthStorage -------------------------------------
func (s *PostgresStorage) CreateAuthRequest(ctx context.Context, req *oidc.AuthRequest, id string) (op.AuthRequest, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) AuthRequestByID(ctx context.Context, id string) (op.AuthRequest, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) AuthRequestByCode(ctx context.Context, code string) (op.AuthRequest, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) SaveAuthCode(ctx context.Context, code string, authRequestID string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) DeleteAuthRequest(ctx context.Context, id string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) CreateAccessToken(ctx context.Context, request op.TokenRequest) (accessTokenID string, expiration time.Time, err error) {
	return "", time.Time{}, ErrNotImplemented
}

func (s *PostgresStorage) CreateAccessAndRefreshTokens(ctx context.Context, request op.TokenRequest, currentRefreshToken string) (accessTokenID string, newRefreshToken string, expiration time.Time, err error) {
	return "", "", time.Time{}, ErrNotImplemented
}

func (s *PostgresStorage) TokenRequestByRefreshToken(ctx context.Context, refreshToken string) (op.RefreshTokenRequest, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) TerminateSession(ctx context.Context, userID string, clientID string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) RevokeToken(ctx context.Context, tokenOrTokenID string, userID string, clientID string) *oidc.Error {
	// return a generic unsupported grant error for now
	return nil
}

func (s *PostgresStorage) GetRefreshTokenInfo(ctx context.Context, clientID string, token string) (userID string, tokenID string, err error) {
	return "", "", ErrNotImplemented
}

func (s *PostgresStorage) SigningKey(ctx context.Context) (op.SigningKey, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) SignatureAlgorithms(ctx context.Context) ([]jose.SignatureAlgorithm, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) KeySet(ctx context.Context) ([]op.Key, error) {
	return nil, ErrNotImplemented
}

// ------------------------ OPStorage ---------------------------------------
func (s *PostgresStorage) GetClientByClientID(ctx context.Context, clientID string) (op.Client, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) AuthorizeClientIDSecret(ctx context.Context, clientID, clientSecret string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) SetUserinfoFromScopes(ctx context.Context, userinfo *oidc.UserInfo, userID, clientID string, scopes []string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) SetUserinfoFromToken(ctx context.Context, userinfo *oidc.UserInfo, tokenID, subject, origin string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) SetIntrospectionFromToken(ctx context.Context, userinfo *oidc.IntrospectionResponse, tokenID, subject, clientID string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) GetPrivateClaimsFromScopes(ctx context.Context, userID, clientID string, scopes []string) (map[string]any, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) GetKeyByIDAndClientID(ctx context.Context, keyID, clientID string) (*jose.JSONWebKey, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) ValidateJWTProfileScopes(ctx context.Context, userID string, scopes []string) ([]string, error) {
	return nil, ErrNotImplemented
}

// ------------------- Optional / Additional Interfaces ---------------------
// Client credentials
func (s *PostgresStorage) ClientCredentials(ctx context.Context, clientID, clientSecret string) (op.Client, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) ClientCredentialsTokenRequest(ctx context.Context, clientID string, scopes []string) (op.TokenRequest, error) {
	return nil, ErrNotImplemented
}

// Token exchange
func (s *PostgresStorage) ValidateTokenExchangeRequest(ctx context.Context, request op.TokenExchangeRequest) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) CreateTokenExchangeRequest(ctx context.Context, request op.TokenExchangeRequest) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) GetPrivateClaimsFromTokenExchangeRequest(ctx context.Context, request op.TokenExchangeRequest) (map[string]any, error) {
	return nil, ErrNotImplemented
}

func (s *PostgresStorage) SetUserinfoFromTokenExchangeRequest(ctx context.Context, userinfo *oidc.UserInfo, request op.TokenExchangeRequest) error {
	return ErrNotImplemented
}

// Device authorization
func (s *PostgresStorage) StoreDeviceAuthorization(ctx context.Context, clientID, deviceCode, userCode string, expires time.Time, scopes []string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) GetDeviceAuthorizatonState(ctx context.Context, clientID, deviceCode string) (*op.DeviceAuthorizationState, error) {
	return nil, ErrNotImplemented
}

// Optional: If you want to implement custom EndSession handling
func (s *PostgresStorage) TerminateSessionFromRequest(ctx context.Context, endSessionRequest *op.EndSessionRequest) (string, error) {
	return "", ErrNotImplemented
}

// Optional helpers for JWT profile
func (s *PostgresStorage) JWTProfileTokenType(ctx context.Context, request op.TokenRequest) (op.AccessTokenType, error) {
	return 0, ErrNotImplemented
}

// Can set additional claims from ID token requests
func (s *PostgresStorage) SetUserinfoFromRequest(ctx context.Context, userinfo *oidc.UserInfo, request op.IDTokenRequest, scopes []string) error {
	return ErrNotImplemented
}

func (s *PostgresStorage) GetPrivateClaimsFromRequest(ctx context.Context, request op.TokenRequest, restrictedScopes []string) (map[string]any, error) {
	return nil, ErrNotImplemented
}
