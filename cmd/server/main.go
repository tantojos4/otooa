package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/tantojos4/otooa/internal/handlers"
	"github.com/tantojos4/otooa/internal/repository"
	"github.com/tantojos4/otooa/internal/repository/inmemory"
	repoPostgres "github.com/tantojos4/otooa/internal/repository/postgres"
)

func main() {
	// Basic config from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create repository (in-memory or Postgres if DATABASE_URL is set)
	var repo repository.Repository
	dsn := os.Getenv("DATABASE_URL")
	var pgStore *repoPostgres.PostgresStorage
	var err error
	if dsn != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pgStore, err = repoPostgres.NewPostgresStorage(ctx, dsn)
		if err != nil {
			fmt.Printf("failed to connect to postgres: %v; falling back to inmemory\n", err)
			repo = inmemory.New()
		} else {
			repo = pgStore
			defer pgStore.Close()
		}
	} else {
		repo = inmemory.New()
	}
	// Avoid "declared and not used" if repo isn't directly used yet.
	_ = repo

	// Prepare chi router and mount handlers
	r := chi.NewRouter()
	r.Get("/health", handlers.HealthHandler)
	r.Get("/", handlers.DefaultHandler)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: withLogging(r),
	}

	// Start server in background
	go func() {
		fmt.Printf("Starting server on %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on OS signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("shutdown error: %v\n", err)
		os.Exit(1)
	}
}

// withLogging is a minimal middleware that prints request lines
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("%s %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
