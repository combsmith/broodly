package db

import (
	"context"
	"errors"
	"fmt"
	"net"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Dialer opens connections to a Cloud SQL instance. *cloudsqlconn.Dialer
// satisfies it.
type Dialer interface {
	Dial(ctx context.Context, instance string, opts ...cloudsqlconn.DialOption) (net.Conn, error)
	Close() error
}

// dialerFactory creates the connector dialer for the given IP type. It is a
// seam so tests can check the connector path without a live Cloud SQL instance.
type dialerFactory func(ctx context.Context, ipType IPType) (Dialer, error)

// Pool is a pgx connection pool that also owns the Cloud SQL connector dialer
// (when one is in use).
type Pool struct {
	*pgxpool.Pool
	dialer Dialer
}

// Close closes the pool, then the connector dialer.
func (p *Pool) Close() {
	p.Pool.Close()
	if p.dialer != nil {
		// Best-effort teardown: Close has no error return and the pool is
		// already closed, so there is nothing useful to do with a failure.
		_ = p.dialer.Close()
	}
}

// NewPool builds a connection pool from DATABASE_URL. When the URL carries
// instance=, connections are dialled through the Cloud SQL Go Connector;
// otherwise pgx connects to the URL's host directly. Connections are opened
// lazily, so NewPool itself does not contact the database.
func NewPool(ctx context.Context, databaseURL string) (*Pool, error) {
	return newPool(ctx, databaseURL, newCloudSQLDialer)
}

func newPool(ctx context.Context, databaseURL string, newDialer dialerFactory) (*Pool, error) {
	cfg, err := ParseURL(databaseURL)
	if err != nil {
		return nil, err
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		// pgconn.ParseConfigError exposes the raw connection string, so it is
		// deliberately not wrapped or echoed.
		return nil, errors.New("db: DATABASE_URL has invalid connection parameters")
	}

	var dialer Dialer
	if cfg.UsesConnector() {
		dialer, err = newDialer(context.Background(), cfg.IPType)
		if err != nil {
			return nil, fmt.Errorf("db: create Cloud SQL connector dialer: %w", err)
		}
		instance := cfg.Instance
		poolCfg.ConnConfig.DialFunc = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.Dial(ctx, instance)
		}
		// The connector already encrypts the connection (mTLS to the instance),
		// so pgx must not negotiate TLS on top of it or fall back to other hosts.
		// pgx resolves the URL host before calling DialFunc; the host is
		// unused on this path, so skip DNS so it can't fail the connection.
		poolCfg.ConnConfig.LookupFunc = func(_ context.Context, host string) ([]string, error) {
			return []string{host}, nil
		}
		poolCfg.ConnConfig.TLSConfig = nil
		poolCfg.ConnConfig.Fallbacks = nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		if dialer != nil {
			// Already returning the pool-creation error; a secondary close
			// failure would only mask it.
			_ = dialer.Close()
		}
		return nil, fmt.Errorf("db: create connection pool: %w", err)
	}
	return &Pool{Pool: pool, dialer: dialer}, nil
}

func newCloudSQLDialer(_ context.Context, ipType IPType) (Dialer, error) {
	ipOpt := cloudsqlconn.WithPrivateIP()
	if ipType == IPTypePublic {
		ipOpt = cloudsqlconn.WithPublicIP()
	}
	// The connector's background refresh goroutines live until Close, so they
	// must not be tied to a (possibly short-lived) caller context.
	return cloudsqlconn.NewDialer(context.Background(), cloudsqlconn.WithDefaultDialOptions(ipOpt))
}
