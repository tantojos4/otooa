package repository

import "context"

// Repository defines the database operations that the services layer relies on.
// Keep the interface minimal and add methods as needed when implementing features.
type Repository interface {
	// Ping verifies DB connectivity.
	Ping(ctx context.Context) error
}
