package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func TestDefaultPostgresConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultPostgresConfig("postgres://example")

	if cfg.DatabaseURL != "postgres://example" {
		t.Fatalf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "postgres://example")
	}
	if cfg.ConnectTimeout != connectTimeout {
		t.Fatalf("ConnectTimeout = %s, want %s", cfg.ConnectTimeout, connectTimeout)
	}
	if cfg.MaxConns != defaultMaxConns {
		t.Fatalf("MaxConns = %d, want %d", cfg.MaxConns, defaultMaxConns)
	}
	if cfg.MinConns != defaultMinConns {
		t.Fatalf("MinConns = %d, want %d", cfg.MinConns, defaultMinConns)
	}
	if cfg.MaxConnLifetime != defaultMaxLifetime {
		t.Fatalf("MaxConnLifetime = %s, want %s", cfg.MaxConnLifetime, defaultMaxLifetime)
	}
	if cfg.MaxConnIdleTime != defaultMaxIdleTime {
		t.Fatalf("MaxConnIdleTime = %s, want %s", cfg.MaxConnIdleTime, defaultMaxIdleTime)
	}
}

func TestNewPostgresPoolWithConfigRequiresDatabaseURL(t *testing.T) {
	t.Parallel()

	_, err := NewPostgresPoolWithConfig(PostgresConfig{})
	if err == nil {
		t.Fatal("expected error for missing database URL")
	}
	if err.Error() != "database URL is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewPostgresPoolFromEnvRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := NewPostgresPoolFromEnv()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
	if err.Error() != "DATABASE_URL is not set" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestApplyPoolConfigPreservesParsedDefaultsForZeroValues(t *testing.T) {
	t.Parallel()

	config, err := pgxpool.ParseConfig("postgres://example.com/db?pool_max_conns=7&pool_min_conns=3&pool_max_conn_lifetime=2h&pool_max_conn_idle_time=10m")
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	applyPoolConfig(config, PostgresConfig{DatabaseURL: "postgres://example.com/db"})

	if config.MaxConns != 7 {
		t.Fatalf("MaxConns = %d, want %d", config.MaxConns, 7)
	}
	if config.MinConns != 3 {
		t.Fatalf("MinConns = %d, want %d", config.MinConns, 3)
	}
	if config.MaxConnLifetime != 2*time.Hour {
		t.Fatalf("MaxConnLifetime = %s, want %s", config.MaxConnLifetime, 2*time.Hour)
	}
	if config.MaxConnIdleTime != 10*time.Minute {
		t.Fatalf("MaxConnIdleTime = %s, want %s", config.MaxConnIdleTime, 10*time.Minute)
	}
}

func TestApplyPoolConfigOverridesExplicitValues(t *testing.T) {
	t.Parallel()

	config, err := pgxpool.ParseConfig("postgres://example.com/db?pool_max_conns=7&pool_min_conns=3&pool_max_conn_lifetime=2h&pool_max_conn_idle_time=10m")
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	applyPoolConfig(config, PostgresConfig{
		DatabaseURL:     "postgres://example.com/db",
		MaxConns:        12,
		MinConns:        4,
		MaxConnLifetime: 90 * time.Minute,
		MaxConnIdleTime: 20 * time.Minute,
	})

	if config.MaxConns != 12 {
		t.Fatalf("MaxConns = %d, want %d", config.MaxConns, 12)
	}
	if config.MinConns != 4 {
		t.Fatalf("MinConns = %d, want %d", config.MinConns, 4)
	}
	if config.MaxConnLifetime != 90*time.Minute {
		t.Fatalf("MaxConnLifetime = %s, want %s", config.MaxConnLifetime, 90*time.Minute)
	}
	if config.MaxConnIdleTime != 20*time.Minute {
		t.Fatalf("MaxConnIdleTime = %s, want %s", config.MaxConnIdleTime, 20*time.Minute)
	}
}

func TestPostgresSmoke(t *testing.T) {
	if os.Getenv("DATABASE_SMOKE_TEST") != "1" {
		t.Skip("set DATABASE_SMOKE_TEST=1 to run live database smoke test")
	}

	databaseURL := testDatabaseURL(t)

	pool, err := NewPostgresPool(databaseURL)
	if err != nil {
		t.Fatalf("NewPostgresPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var currentDatabase string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&currentDatabase); err != nil {
		t.Fatalf("current_database query failed: %v", err)
	}
	if currentDatabase != "incident_investigator" {
		t.Fatalf("current database = %q, want %q", currentDatabase, "incident_investigator")
	}

	var tableName string
	if err := pool.QueryRow(ctx, "SELECT to_regclass('public.events')::text").Scan(&tableName); err != nil {
		t.Fatalf("events table lookup failed: %v", err)
	}
	if tableName != "events" {
		t.Fatalf("events table lookup = %q, want %q", tableName, "events")
	}
}

func testDatabaseURL(t *testing.T) string {
	t.Helper()

	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		return databaseURL
	}

	envPath := filepath.Join("..", "..", ".env")
	values, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", envPath, err)
	}

	databaseURL := values["DATABASE_URL"]
	if databaseURL == "" {
		t.Fatalf("DATABASE_URL is missing from %s", envPath)
	}

	return databaseURL
}
