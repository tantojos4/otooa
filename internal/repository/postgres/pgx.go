package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStorage holds a pgx connection pool and acts as the receiver for
// all Postgres-specific repository implementations.
type PostgresStorage struct {
	pool *pgxpool.Pool
}

// NewPostgresStorage creates a new pool and returns a configured PostgresStorage.
// dsn expects a connection string like: postgres://user:pass@host:port/dbname
func NewPostgresStorage(ctx context.Context, dsn string) (*PostgresStorage, error) {
	if dsn == "" {
		return nil, fmt.Errorf("empty connection string")
	}
	// default connect config derived from dsn; caller can optimize with config.
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	// Set some sane defaults for the pool
	pool.Config().MaxConns = 25
	pool.Config().MinConns = 2
	pool.Config().MaxConnLifetime = 5 * time.Minute
	return &PostgresStorage{pool: pool}, nil
}

// Close releases the connection pool resources.
func (s *PostgresStorage) Close() {
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
}

// Ping verifies DB connectivity via pgxpool.Ping.
func (s *PostgresStorage) Ping(ctx context.Context) error {
	if s.pool == nil {
		return fmt.Errorf("pool is uninitialized")
	}
	// Ping uses a short context to detect quick connectivity problems
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.pool.Ping(pingCtx)
}
