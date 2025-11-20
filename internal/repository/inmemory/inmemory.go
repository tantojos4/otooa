package inmemory

import "context"

// InMemoryRepository is a lightweight repository used for development and tests.
type InMemoryRepository struct{}

// New creates a new InMemoryRepository
func New() *InMemoryRepository { return &InMemoryRepository{} }

// Ping is a no-op but satisfies the repository contract.
func (r *InMemoryRepository) Ping(ctx context.Context) error { return nil }
