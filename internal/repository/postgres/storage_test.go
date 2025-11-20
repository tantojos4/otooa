package postgres

import (
	"context"
	"testing"
)

func TestNewPostgresStorage_EmptyDSN(t *testing.T) {
	ctx := context.Background()
	_, err := NewPostgresStorage(ctx, "")
	if err == nil {
		t.Fatal("expected an error when DSN is empty")
	}
}
