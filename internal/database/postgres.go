package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connectTimeout     = 5 * time.Second
	defaultMaxConns    = 10
	defaultMinConns    = 2
	defaultMaxLifetime = time.Hour
	defaultMaxIdleTime = 15 * time.Minute
)

type PostgresConfig struct {
	DatabaseURL     string
	ConnectTimeout  time.Duration
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func DefaultPostgresConfig(databaseURL string) PostgresConfig {
	return PostgresConfig{
		DatabaseURL:     databaseURL,
		ConnectTimeout:  connectTimeout,
		MaxConns:        defaultMaxConns,
		MinConns:        defaultMinConns,
		MaxConnLifetime: defaultMaxLifetime,
		MaxConnIdleTime: defaultMaxIdleTime,
	}
}

func NewPostgresPool(databaseURL string) (*pgxpool.Pool, error) {
	return NewPostgresPoolWithConfig(DefaultPostgresConfig(databaseURL))
}

func NewPostgresPoolWithConfig(cfg PostgresConfig) (*pgxpool.Pool, error) {
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("database URL is required")
	}

	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = connectTimeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	config, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	applyPoolConfig(config, cfg)

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

func applyPoolConfig(config *pgxpool.Config, cfg PostgresConfig) {
	if cfg.MaxConns > 0 {
		config.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		config.MinConns = cfg.MinConns
	}
	if cfg.MaxConnLifetime > 0 {
		config.MaxConnLifetime = cfg.MaxConnLifetime
	}
	if cfg.MaxConnIdleTime > 0 {
		config.MaxConnIdleTime = cfg.MaxConnIdleTime
	}
}

func NewPostgresPoolFromEnv() (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	return NewPostgresPoolWithConfig(DefaultPostgresConfig(databaseURL))
}
