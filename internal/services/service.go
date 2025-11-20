package services

import (
	"context"
	"github.com/tantojos4/otooa/internal/repository"
)

// Service is the root of business logic; wire repositories here.
type Service struct {
	repo repository.Repository
}

// New creates a new Service instance wired with a repository.
func New(r repository.Repository) *Service {
	return &Service{repo: r}
}

// Ping calls through to the repo to validate connectivity.
func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
