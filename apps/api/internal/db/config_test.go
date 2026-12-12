package db

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testInstance = "broodly-prod:us-central1:broodly-db"

func TestParseURL_InstanceWithPrivateIPType(t *testing.T) {
	cfg, err := ParseURL("postgres://broodly-app:s3cret@/broodly?instance=" + testInstance + "&ip_type=PRIVATE")
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.Instance != testInstance {
		t.Errorf("Instance = %q, want %q", cfg.Instance, testInstance)
	}
	if cfg.IPType != IPTypePrivate {
		t.Errorf("IPType = %q, want %q", cfg.IPType, IPTypePrivate)
	}
	if !cfg.UsesConnector() {
		t.Error("UsesConnector() = false, want true")
	}
	assertNoConnectorParams(t, cfg.DSN)
}

func TestParseURL_InstanceWithoutIPTypeDefaultsToPrivate(t *testing.T) {
	cfg, err := ParseURL("postgres://broodly-app:s3cret@/broodly?instance=" + testInstance)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.IPType != IPTypePrivate {
		t.Errorf("IPType = %q, want default %q", cfg.IPType, IPTypePrivate)
	}
	assertNoConnectorParams(t, cfg.DSN)
}

func TestParseURL_InstanceWithPublicIPType(t *testing.T) {
	cfg, err := ParseURL("postgres://broodly-app:s3cret@/broodly?instance=" + testInstance + "&ip_type=public")
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.IPType != IPTypePublic {
		t.Errorf("IPType = %q, want %q", cfg.IPType, IPTypePublic)
	}
}

func TestParseURL_PreservesOtherQueryParams(t *testing.T) {
	cfg, err := ParseURL("postgres://u:p@/broodly?instance=" + testInstance + "&ip_type=PRIVATE&application_name=broodly-api")
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	assertNoConnectorParams(t, cfg.DSN)
	pc, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig(DSN): %v", err)
	}
	if got := pc.ConnConfig.RuntimeParams["application_name"]; got != "broodly-api" {
		t.Errorf("application_name = %q, want %q", got, "broodly-api")
	}
}

func TestParseURL_PlainHostConnectsDirectly(t *testing.T) {
	raw := "postgres://broodly:broodly@localhost:5432/broodly?sslmode=disable"
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.UsesConnector() {
		t.Error("UsesConnector() = true, want false for a plain host URL")
	}
	if cfg.Instance != "" {
		t.Errorf("Instance = %q, want empty", cfg.Instance)
	}
	pc, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig(DSN): %v", err)
	}
	if pc.ConnConfig.Host != "localhost" || pc.ConnConfig.Port != 5432 {
		t.Errorf("host:port = %s:%d, want localhost:5432", pc.ConnConfig.Host, pc.ConnConfig.Port)
	}
}

func TestParseURL_HostQueryParameterAsConnector(t *testing.T) {
	raw := "postgres://broodly-app:s3cret@localhost/broodly?host=/cloudsql/" + testInstance + "&ip_type=PRIVATE"
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.Instance != testInstance {
		t.Errorf("Instance = %q, want %q", cfg.Instance, testInstance)
	}
	if cfg.IPType != IPTypePrivate {
		t.Errorf("IPType = %q, want %q", cfg.IPType, IPTypePrivate)
	}
	if !cfg.UsesConnector() {
		t.Error("UsesConnector() = false, want true")
	}
	assertNoConnectorParams(t, cfg.DSN)
}

func TestParseURL_HostQueryParameterDefaultsToPublicIP(t *testing.T) {
	raw := "postgres://broodly-app:s3cret@localhost/broodly?host=/cloudsql/" + testInstance
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.Instance != testInstance {
		t.Errorf("Instance = %q, want %q", cfg.Instance, testInstance)
	}
	if cfg.IPType != IPTypePublic {
		t.Errorf("IPType = %q, want default %q", cfg.IPType, IPTypePublic)
	}
	if !cfg.UsesConnector() {
		t.Error("UsesConnector() = false, want true")
	}
}

func TestParseURL_BadIPTypeFails(t *testing.T) {
	_, err := ParseURL("postgres://broodly-app:s3cret@/broodly?instance=" + testInstance + "&ip_type=PSC")
	if err == nil {
		t.Fatal("ParseURL: expected error for ip_type=PSC, got nil")
	}
	if !strings.Contains(err.Error(), "ip_type") {
		t.Errorf("error %q should mention ip_type", err)
	}
	assertNoSecret(t, err, "s3cret")
}

func TestParseURL_BadIPTypeWithoutInstanceFails(t *testing.T) {
	_, err := ParseURL("postgres://u:s3cret@localhost/broodly?ip_type=SOMETIMES")
	if err == nil {
		t.Fatal("ParseURL: expected error for invalid ip_type, got nil")
	}
	assertNoSecret(t, err, "s3cret")
}

func TestParseURL_PasswordWithReservedCharacters(t *testing.T) {
	// Password "p@ss:w/rd?#%&=" URL-encoded.
	const password = "p@ss:w/rd?#%&="
	raw := "postgres://broodly-app:p%40ss%3Aw%2Frd%3F%23%25%26%3D@/broodly?instance=" + testInstance + "&ip_type=PRIVATE"
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	pc, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig(DSN): %v", err)
	}
	if pc.ConnConfig.Password != password {
		t.Errorf("password did not round-trip: got %q, want %q", pc.ConnConfig.Password, password)
	}
	if pc.ConnConfig.User != "broodly-app" || pc.ConnConfig.Database != "broodly" {
		t.Errorf("user/db = %q/%q, want broodly-app/broodly", pc.ConnConfig.User, pc.ConnConfig.Database)
	}
}

func TestParseURL_MalformedURLDoesNotLeakSecrets(t *testing.T) {
	cases := map[string]string{
		"bad escape":   "postgres://broodly-app:s3cret%zz@/broodly?instance=" + testInstance,
		"control char": "postgres://broodly-app:s3cret@/bro\x7fodly\n",
		"wrong scheme": "mysql://broodly-app:s3cret@localhost/broodly",
		"not a url":    "user=broodly-app password=s3cret dbname=broodly",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseURL(raw)
			if err == nil {
				t.Fatalf("ParseURL(%s): expected error, got nil", name)
			}
			assertNoSecret(t, err, "s3cret")
			assertNoSecret(t, err, raw)
		})
	}
}

func TestParseURL_EmptyFails(t *testing.T) {
	if _, err := ParseURL(""); err == nil {
		t.Fatal("ParseURL(\"\"): expected error, got nil")
	}
}

func TestParseURL_EmptyInstanceFails(t *testing.T) {
	_, err := ParseURL("postgres://u:s3cret@/broodly?instance=&ip_type=PRIVATE")
	if err == nil {
		t.Fatal("ParseURL: expected error for empty instance, got nil")
	}
	assertNoSecret(t, err, "s3cret")
}

func assertNoConnectorParams(t *testing.T, dsn string) {
	t.Helper()
	if strings.Contains(dsn, "instance=") || strings.Contains(dsn, "ip_type=") {
		t.Errorf("DSN still carries connector params: instance/ip_type must be stripped")
	}
}

func assertNoSecret(t *testing.T, err error, secret string) {
	t.Helper()
	if strings.Contains(err.Error(), secret) {
		t.Errorf("error message leaks secret material")
	}
}

func TestParseURL_EmptyCloudSQLHostInstanceFails(t *testing.T) {
	if _, err := ParseURL("postgres://u:p@/db?host=/cloudsql/"); err == nil {
		t.Fatal("ParseURL: expected error for host=/cloudsql/ with no instance")
	}
}

func TestParseURL_HostQueryParameterExplicitPublicIP(t *testing.T) {
	raw := "postgres://broodly-app:s3cret@localhost/broodly?host=/cloudsql/" + testInstance + "&ip_type=public"
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.IPType != IPTypePublic {
		t.Errorf("IPType = %q, want %q", cfg.IPType, IPTypePublic)
	}
}

func TestParseURL_HostQueryParameterExplicitPrivateOverridesPublicDefault(t *testing.T) {
	raw := "postgres://broodly-app:s3cret@localhost/broodly?host=/cloudsql/" + testInstance + "&ip_type=private"
	cfg, err := ParseURL(raw)
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.IPType != IPTypePrivate {
		t.Errorf("IPType = %q, want %q", cfg.IPType, IPTypePrivate)
	}
}

func TestParseURL_TrimsSurroundingWhitespace(t *testing.T) {
	// Secrets created with a bash here-string carry a trailing newline.
	cfg, err := ParseURL("  postgres://broodly-app:s3cret@db.internal:5432/broodly\n")
	if err != nil {
		t.Fatalf("ParseURL: unexpected error: %v", err)
	}
	if cfg.UsesConnector() {
		t.Error("UsesConnector() = true, want false")
	}
	if strings.ContainsAny(cfg.DSN, "\n ") {
		t.Errorf("DSN contains whitespace: %q", cfg.DSN)
	}
}

func TestParseURL_QueryValuesRoundTrip(t *testing.T) {
	cases := map[string]struct {
		query string
		check func(t *testing.T, pc *pgxpool.Config)
	}{
		"password with space": {
			query: "password=a%20b",
			check: func(t *testing.T, pc *pgxpool.Config) {
				if got := pc.ConnConfig.Password; got != "a b" {
					t.Errorf("password = %q, want %q", got, "a b")
				}
			},
		},
		"password with literal plus": {
			query: "password=a%2Bb",
			check: func(t *testing.T, pc *pgxpool.Config) {
				if got := pc.ConnConfig.Password; got != "a+b" {
					t.Errorf("password = %q, want %q", got, "a+b")
				}
			},
		},
		"password with raw plus": {
			query: "password=a+b",
			check: func(t *testing.T, pc *pgxpool.Config) {
				if got := pc.ConnConfig.Password; got != "a+b" {
					t.Errorf("password = %q, want %q", got, "a+b")
				}
			},
		},
		"options with space": {
			query: "options=-c%20statement_timeout%3D5000",
			check: func(t *testing.T, pc *pgxpool.Config) {
				if got := pc.ConnConfig.RuntimeParams["options"]; got != "-c statement_timeout=5000" {
					t.Errorf("options = %q, want %q", got, "-c statement_timeout=5000")
				}
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := ParseURL("postgres://u@localhost/db?instance=" + testInstance + "&" + tc.query)
			if err != nil {
				t.Fatalf("ParseURL: unexpected error: %v", err)
			}
			pc, err := pgxpool.ParseConfig(cfg.DSN)
			if err != nil {
				t.Fatalf("pgxpool.ParseConfig(DSN): %v", err)
			}
			tc.check(t, pc)
		})
	}
}
