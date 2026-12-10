package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/broodly/api/internal/db"
)

const startupPingTimeout = 10 * time.Second

func main() {
	ctx := context.Background()

	pool, err := openDatabase(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if pool == nil {
		log.Printf("DATABASE_URL is not set; starting without a database pool")
	} else {
		defer pool.Close()
		go pingDatabase(ctx, pool)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprintf(w, `{"status":"ok"}`); err != nil {
			log.Printf("health check: write response: %v", err)
		}
	})

	addr := ":8080"
	log.Printf("Broodly API server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// openDatabase builds the connection pool when databaseURL is set. It returns
// (nil, nil) when databaseURL is empty so the server can still serve /health.
func openDatabase(ctx context.Context, databaseURL string) (*db.Pool, error) {
	if databaseURL == "" {
		return nil, nil
	}
	return db.NewPool(ctx, databaseURL)
}

// pingDatabase reports database reachability at startup without blocking or
// failing the server.
func pingDatabase(ctx context.Context, pool *db.Pool) {
	ctx, cancel := context.WithTimeout(ctx, startupPingTimeout)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		log.Printf("database: startup ping failed: %v", err)
		return
	}
	log.Printf("database: connected")
}
