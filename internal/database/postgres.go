package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sonsonha/e-commerce-api-go/internal/config"
)

// DB is the global database connection pool
// Uses pgxpool for efficient connection pool management
var DB *pgxpool.Pool

// Connect initializes connection pool to PostgreSQL
// Connection pool helps reuse connections, avoiding overhead of creating new connections
func Connect(cfg *config.DatabaseConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Parse connection string and config pool
	poolConfig, err := pgxpool.ParseConfig(cfg.GetDSN())
	if err != nil {
		return fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Configure connection pool
	// MaxConns: Maximum number of connections in pool
	// MinConns: Minimum number of connections to keep
	// MaxConnLifetime: Maximum lifetime of a connection
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	DB = pool
	return nil
}

// Close closes the connection pool
// Should be called during application shutdown to cleanup resources
func Close() {
	if DB != nil {
		DB.Close()
	}
}

// HealthCheck checks database connection
func HealthCheck(ctx context.Context) error {
	return DB.Ping(ctx)
}
