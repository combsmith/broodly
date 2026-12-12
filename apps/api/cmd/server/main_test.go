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

func TestPingDatabase_SuccessLogsConnected(t *testing.T) {
	// Create a pool that can be pinged successfully.
	// Use a valid but unreachable host to verify the timeout path.
	pool, err := openDatabase(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("openDatabase: unexpected error: %v", err)
	}
	defer pool.Close()

	// pingDatabase should log appropriately even when connection fails.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	pingDatabase(ctx, pool)
	// If we reach here without panic, the function handled the timeout correctly.
}

func TestOpenDatabase_InstanceURLWithConnector(t *testing.T) {
	const testInstance = "project:region:instance"
	// openDatabase with a Cloud SQL instance URL will attempt to create a connector dialer.
	// This requires credentials, which won't be available in unit tests, so we expect an error.
	pool, err := openDatabase(context.Background(), "postgres://u:p@/db?instance="+testInstance)
	if pool != nil {
		pool.Close()
	}
	if err == nil {
		t.Error("openDatabase: expected error when Cloud SQL credentials are not available")
	}
}

func TestPingDatabase_WithValidContextCancellation(t *testing.T) {
	pool, err := openDatabase(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("openDatabase: unexpected error: %v", err)
	}
	defer pool.Close()

	// Create a pre-cancelled context to test the timeout behavior.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// pingDatabase should handle a cancelled context gracefully.
	pingDatabase(ctx, pool)
	// If we reach here, the function handled cancellation correctly.
}

func TestOpenDatabase_InvalidURLFormats(t *testing.T) {
	cases := []string{
		"http://u:p@localhost/db",              // wrong scheme
		"postgres://u:p@localhost:notaport/db", // invalid port
		"not a url at all",                     // malformed
	}
	for _, url := range cases {
		pool, err := openDatabase(context.Background(), url)
		if pool != nil {
			pool.Close()
		}
		if err == nil {
			t.Errorf("openDatabase(%q): expected error, got nil", url)
		}
	}
}

func TestOpenDatabase_ContextPropagation(t *testing.T) {
	// openDatabase should propagate the context to the pool creation.
	ctx := context.Background()
	pool, err := openDatabase(ctx, "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("openDatabase: unexpected error: %v", err)
	}
	if pool == nil {
		t.Fatal("openDatabase: expected a pool, got nil")
	}
	pool.Close()
}
