package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func setupRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return r
}

func TestHealthEndpoint(t *testing.T) {
	r := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	expected := `{"status":"ok"}`
	if w.Body.String() != expected {
		t.Errorf("expected body %q, got %q", expected, w.Body.String())
	}
}

func TestOpenDatabase_UnsetURLSkipsPool(t *testing.T) {
	pool, err := openDatabase(context.Background(), "")
	if err != nil {
		t.Fatalf("openDatabase(\"\"): unexpected error: %v", err)
	}
	if pool != nil {
		t.Error("openDatabase(\"\"): expected no pool when DATABASE_URL is unset")
	}
}

func TestOpenDatabase_InvalidURLFails(t *testing.T) {
	if _, err := openDatabase(context.Background(), "mysql://u:p@localhost/db"); err == nil {
		t.Fatal("openDatabase: expected error for an invalid DATABASE_URL")
	}
}

func TestOpenDatabase_PlainHostOpensLazily(t *testing.T) {
	pool, err := openDatabase(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("openDatabase: unexpected error: %v", err)
	}
	if pool == nil {
		t.Fatal("openDatabase: expected a pool")
	}
	pool.Close()
}

func TestPingDatabase_UnreachableHostCompletes(t *testing.T) {
	// pingDatabase should complete even if the database is unreachable, without
	// blocking or failing the server startup. This tests that it handles connection
	// failures gracefully.
	pool, err := openDatabase(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("openDatabase: unexpected error: %v", err)
	}
	defer pool.Close()

	// pingDatabase should complete without panic, even with an unreachable host.
	done := make(chan struct{})
	go func() {
		pingDatabase(context.Background(), pool)
		close(done)
	}()

	// Wait with a timeout to ensure pingDatabase doesn't hang forever.
	select {
	case <-done:
		// Success: pingDatabase completed
	case <-time.After(5 * time.Second):
		t.Fatal("pingDatabase took too long to complete")
	}
}
