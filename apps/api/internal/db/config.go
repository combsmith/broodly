// Package db builds the API's PostgreSQL connection pool from DATABASE_URL.
//
// Two URL shapes are supported:
//
//   - Cloud SQL via the Cloud SQL Go Connector. The URL carries the instance
//     connection name instead of a host:
//     postgres://user:<url-encoded password>@/dbname?instance=project:region:instance&ip_type=PRIVATE
//     ip_type is PRIVATE (the default when absent) or PUBLIC.
//   - Cloud SQL via the legacy socket-style host parameter, as documented in
//     infra/terraform/GCP_SETUP.md:
//     postgres://user:pass@/dbname?host=/cloudsql/project:region:instance
//     When ip_type is absent here the connector dials the PUBLIC IP; an
//     explicit ip_type=PRIVATE or ip_type=PUBLIC is honoured.
//   - A direct connection to an ordinary host (local PostgreSQL, CI test
//     containers): postgres://user:pass@localhost:5432/dbname
//
// Errors produced here never contain the password or the full URL.
package db

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// IPType selects which Cloud SQL IP address the connector dials.
type IPType string

const (
	// IPTypePrivate dials the instance's private (VPC) IP address.
	IPTypePrivate IPType = "PRIVATE"
	// IPTypePublic dials the instance's public IP address.
	IPTypePublic IPType = "PUBLIC"
)

const (
	paramInstance = "instance"
	paramIPType   = "ip_type"
)

// Config is a parsed DATABASE_URL.
type Config struct {
	// Instance is the Cloud SQL instance connection name
	// (project:region:instance). Empty means a direct connection.
	Instance string
	// IPType is the Cloud SQL IP type. Only meaningful when Instance is set.
	IPType IPType
	// DSN is the connection URL handed to pgx, with the connector-only
	// parameters (instance, ip_type) removed. It contains the password and
	// must never be logged.
	DSN string
}

// UsesConnector reports whether connections go through the Cloud SQL Go Connector.
func (c Config) UsesConnector() bool {
	return c.Instance != ""
}

// ParseURL parses a DATABASE_URL. Returned errors are safe to log: they never
// include the password or the URL itself.
func ParseURL(raw string) (Config, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Config{}, errors.New("db: DATABASE_URL is empty")
	}

	// url.Parse errors embed the input, so they are deliberately not wrapped.
	u, err := url.Parse(raw)
	if err != nil {
		return Config{}, errors.New("db: DATABASE_URL is not a valid URL")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return Config{}, errors.New(`db: DATABASE_URL must use the "postgres" or "postgresql" scheme`)
	}

	// pgx keeps a raw "+" literal, but url.ParseQuery would turn it into a
	// space. Escape it first so the value survives the re-encoding below.
	q, err := url.ParseQuery(strings.ReplaceAll(u.RawQuery, "+", "%2B"))
	if err != nil {
		return Config{}, errors.New("db: DATABASE_URL has a malformed query string")
	}

	ipType, err := parseIPType(q.Get(paramIPType))
	if err != nil {
		return Config{}, err
	}
	ipTypeExplicit := strings.TrimSpace(q.Get(paramIPType)) != ""

	cfg := Config{IPType: ipType}
	if q.Has(paramInstance) {
		cfg.Instance = strings.TrimSpace(q.Get(paramInstance))
		if cfg.Instance == "" {
			return Config{}, errors.New("db: DATABASE_URL has an empty instance parameter")
		}
	}

	if cfg.Instance == "" && q.Has("host") {
		host := strings.TrimSpace(q.Get("host"))
		if strings.HasPrefix(host, "/cloudsql/") {
			cfg.Instance = strings.TrimSpace(strings.TrimPrefix(host, "/cloudsql/"))
			if cfg.Instance == "" {
				return Config{}, errors.New("db: DATABASE_URL has an empty Cloud SQL instance in the host parameter")
			}
			// Host-derived instances default to PUBLIC unless ip_type says otherwise.
			if !ipTypeExplicit {
				cfg.IPType = IPTypePublic
			}
			q.Del("host")
		}
	}

	q.Del(paramInstance)
	q.Del(paramIPType)
	// url.Values.Encode writes spaces as "+", which pgx reads as a literal
	// plus sign. A literal "+" is already encoded as %2B, so every "+" left
	// in the output stands for a space.
	u.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20")
	cfg.DSN = u.String()
	return cfg, nil
}

func parseIPType(v string) (IPType, error) {
	switch IPType(strings.ToUpper(strings.TrimSpace(v))) {
	case "", IPTypePrivate:
		return IPTypePrivate, nil
	case IPTypePublic:
		return IPTypePublic, nil
	default:
		// The value is not secret, but keep it out of the message anyway in
		// case a mangled URL put something sensitive there.
		return "", fmt.Errorf("db: DATABASE_URL ip_type must be %s or %s", IPTypePrivate, IPTypePublic)
	}
}
