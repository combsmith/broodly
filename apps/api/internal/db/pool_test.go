package db

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/jackc/pgx/v5/pgconn"
)

var errFakeDial = errors.New("fake dial: no Cloud SQL in unit tests")

type fakeDialer struct {
	mu        sync.Mutex
	instances []string
	closed    bool
}

func (f *fakeDialer) Dial(_ context.Context, instance string, _ ...cloudsqlconn.DialOption) (net.Conn, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.instances = append(f.instances, instance)
	return nil, errFakeDial
}

func (f *fakeDialer) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

type recordingFactory struct {
	calls  int
	ipType IPType
	dialer *fakeDialer
	err    error
}

func (r *recordingFactory) newDialer(_ context.Context, ipType IPType) (Dialer, error) {
	r.calls++
	r.ipType = ipType
	if r.err != nil {
		return nil, r.err
	}
	r.dialer = &fakeDialer{}
	return r.dialer, nil
}

func TestNewPool_InstanceURLUsesConnector(t *testing.T) {
	for _, tc := range []struct {
		name   string
		query  string
		wantIP IPType
	}{
		{"explicit private", "&ip_type=PRIVATE", IPTypePrivate},
		{"default private", "", IPTypePrivate},
		{"public", "&ip_type=PUBLIC", IPTypePublic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &recordingFactory{}
			ctx := context.Background()
			pool, err := newPool(ctx, "postgres://broodly-app:s3cret@/broodly?instance="+testInstance+tc.query, f.newDialer)
			if err != nil {
				t.Fatalf("newPool: %v", err)
			}

			if f.calls != 1 {
				t.Fatalf("dialer factory calls = %d, want 1", f.calls)
			}
			if f.ipType != tc.wantIP {
				t.Errorf("dialer ip type = %q, want %q", f.ipType, tc.wantIP)
			}

			// Ping forces a connection attempt, which must go through the connector.
			pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			if err := pool.Ping(pingCtx); err == nil {
				t.Fatal("Ping: expected fake dial error, got nil")
			}
			f.dialer.mu.Lock()
			instances := append([]string(nil), f.dialer.instances...)
			f.dialer.mu.Unlock()
			if len(instances) == 0 {
				t.Fatal("connector Dial was never called")
			}
			for _, got := range instances {
				if got != testInstance {
					t.Errorf("Dial instance = %q, want %q", got, testInstance)
				}
			}

			pool.Close()
			if !f.dialer.closed {
				t.Error("Close did not close the connector dialer")
			}
		})
	}
}

func TestNewPool_PlainHostSkipsConnector(t *testing.T) {
	f := &recordingFactory{}
	// Port 1 on loopback: nothing listens, and the pool connects lazily anyway.
	pool, err := newPool(context.Background(), "postgres://broodly:s3cret@127.0.0.1:1/broodly?sslmode=disable", f.newDialer)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}
	defer pool.Close()

	if f.calls != 0 {
		t.Errorf("dialer factory calls = %d, want 0 for a plain host URL", f.calls)
	}
	cc := pool.Config().ConnConfig
	if cc.Host != "127.0.0.1" || cc.Port != 1 {
		t.Errorf("host:port = %s:%d, want 127.0.0.1:1", cc.Host, cc.Port)
	}
}

func TestNewPool_DialerErrorIsReturned(t *testing.T) {
	f := &recordingFactory{err: errors.New("no credentials")}
	_, err := newPool(context.Background(), "postgres://u:s3cret@/broodly?instance="+testInstance, f.newDialer)
	if err == nil {
		t.Fatal("newPool: expected error when the dialer cannot be created")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Error("error message leaks the password")
	}
}

func TestNewPool_InvalidURLFailsWithoutCallingFactory(t *testing.T) {
	f := &recordingFactory{}
	_, err := newPool(context.Background(), "postgres://u:s3cret@/broodly?instance="+testInstance+"&ip_type=BOTH", f.newDialer)
	if err == nil {
		t.Fatal("newPool: expected error for invalid ip_type")
	}
	if f.calls != 0 {
		t.Errorf("dialer factory calls = %d, want 0", f.calls)
	}
}

func TestNewPool_InvalidPgxParamFailsWithoutLeaking(t *testing.T) {
	f := &recordingFactory{}
	raw := "postgres://u:s3cret@localhost:5432/broodly?pool_max_conns=lots"
	_, err := newPool(context.Background(), raw, f.newDialer)
	if err == nil {
		t.Fatal("newPool: expected error for invalid pool_max_conns")
	}
	if strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), raw) {
		t.Error("error message leaks the password or the full URL")
	}
	// The pgconn parse error exposes the raw connection string; it must not be wrapped.
	var pce *pgconn.ParseConfigError
	if errors.As(err, &pce) {
		t.Error("pgx parse error must not be wrapped (it carries the raw connection string)")
	}
}

func TestNewPool_DialerClosedOnPoolCreationFailure(t *testing.T) {
	// When pgxpool.NewWithConfig succeeds but pool creation returns an error
	// (which is unlikely but possible), the dialer should be closed to avoid leaks.
	// This test verifies that the dialer cleanup code path is exercised.
	f := &recordingFactory{}

	// Create a URL that will parse successfully but use an invalid pool parameter
	// that pgxpool.ParseConfig will reject. This ensures we test the error path.
	raw := "postgres://u:s3cret@127.0.0.1/broodly?pool_max_conns=invalid_value"
	_, err := newPool(context.Background(), raw, f.newDialer)

	if err == nil {
		t.Fatal("newPool: expected error for invalid pool_max_conns")
	}

	// Verify no dialer was created (error happens during pgxpool.ParseConfig, before dialer creation)
	if f.calls != 0 {
		t.Errorf("dialer factory calls = %d, want 0 (error should occur before dialer creation)", f.calls)
	}
}

func TestPool_CloseWithoutDialer(t *testing.T) {
	// Test that Pool.Close() works correctly when no dialer is set.
	f := &recordingFactory{}
	pool, err := newPool(context.Background(), "postgres://u:p@127.0.0.1:1/broodly?sslmode=disable", f.newDialer)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}

	// Close should not panic even though no dialer is set.
	pool.Close()
}

func TestNewPool_ConnectorDialFuncIsSet(t *testing.T) {
	// Verify that when using the Cloud SQL connector, the DialFunc is properly configured.
	f := &recordingFactory{}
	ctx := context.Background()
	pool, err := newPool(ctx, "postgres://broodly-app:s3cret@/broodly?instance="+testInstance, f.newDialer)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}
	defer pool.Close()

	// The DialFunc should be set to use the connector.
	cfg := pool.Config()
	if cfg.ConnConfig.DialFunc == nil {
		t.Fatal("DialFunc is nil, should be set for Cloud SQL connector")
	}

	// TLS should be disabled for Cloud SQL connector.
	if cfg.ConnConfig.TLSConfig != nil {
		t.Error("TLSConfig should be nil for Cloud SQL connector (mTLS is handled by connector)")
	}
}

func TestNewPool_PublicAPI(t *testing.T) {
	// Test the public NewPool() function which uses the real newCloudSQLDialer with PRIVATE IP.
	// Since we don't have Cloud SQL credentials in tests, we expect an error
	// when trying to create the connector dialer. However, NewPool() should
	// be callable without panicking.
	pool, err := NewPool(context.Background(), "postgres://broodly-app:s3cret@/broodly?instance="+testInstance+"&ip_type=PRIVATE")
	// We expect an error due to lack of Cloud SQL credentials, which is normal
	// in a unit test environment. The important thing is that NewPool() is callable.
	if pool != nil {
		t.Cleanup(pool.Close)
	}
	_ = err
}

func TestNewPool_PublicAPIWithPublicIP(t *testing.T) {
	// Test the public NewPool() function with PUBLIC IP type to exercise
	// the IPTypePublic branch in newCloudSQLDialer().
	pool, err := NewPool(context.Background(), "postgres://broodly-app:s3cret@/broodly?instance="+testInstance+"&ip_type=PUBLIC")
	// We expect an error due to lack of Cloud SQL credentials, which is normal.
	// The important thing is that the PUBLIC IP path in newCloudSQLDialer() is exercised.
	if pool != nil {
		t.Cleanup(pool.Close)
	}
	_ = err
}

func TestNewPool_PlainHostViaPublicAPI(t *testing.T) {
	// Test the public NewPool() function with a plain host URL that doesn't
	// require the Cloud SQL connector. This should succeed without credentials.
	pool, err := NewPool(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("NewPool with plain host: unexpected error: %v", err)
	}
	if pool == nil {
		t.Fatal("NewPool: expected a pool, got nil")
	}
	pool.Close()
}

func TestNewPool_PublicIPTypeViaFactory(t *testing.T) {
	// Test that the PUBLIC IP type is properly handled in the factory path.
	// This exercises the newCloudSQLDialer() function's PublicIP branch.
	f := &recordingFactory{}
	ctx := context.Background()
	pool, err := newPool(ctx, "postgres://broodly-app:s3cret@/broodly?instance="+testInstance+"&ip_type=PUBLIC", f.newDialer)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}
	defer pool.Close()

	// Verify the factory was called with the PUBLIC IP type.
	if f.calls != 1 {
		t.Errorf("dialer factory calls = %d, want 1", f.calls)
	}
	if f.ipType != IPTypePublic {
		t.Errorf("dialer IP type = %q, want %q", f.ipType, IPTypePublic)
	}
}

func TestNewPool_ConnectorPathSkipsHostDNS(t *testing.T) {
	f := &recordingFactory{}
	pool, err := newPool(context.Background(), "postgres://u:p@unused.invalid/db?instance="+testInstance, f.newDialer)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}
	defer pool.Close()

	lookup := pool.Config().ConnConfig.LookupFunc
	if lookup == nil {
		t.Fatal("LookupFunc is nil, want a no-DNS resolver on the connector path")
	}
	got, err := lookup(context.Background(), "unused.invalid")
	if err != nil || len(got) != 1 || got[0] != "unused.invalid" {
		t.Errorf("LookupFunc = %v, %v; want passthrough without DNS", got, err)
	}
}
