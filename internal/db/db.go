package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect returns a connection pool to the database
func Connect(ctx context.Context) (*pgxpool.Pool, error) {

	dbUrl := os.Getenv("DATABASE_URL")			// Get from env variable later
	if dbUrl == "" {
		dbUrl = "postgres://apex_user:apex_password@localhost:5432/apex_ledger?sslmode=disable"
	}

	// Parse configuration
	config, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	// Performance tuning: Max connections
	config.MaxConns = 50 

	// Create the pool
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}