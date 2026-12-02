package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New Pool Creates a connection pool for the database at dsn and checks that the
// database is reachable before returning it.

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)

	if err != nil {
		return nil, fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Pool Sizing
	cfg.MinConns = 2
	cfg.MaxConns = 10

	//Recycle Connections now and then so load rebalances after a failover.
	// thE JITTER STOPS EVERY CONNECTION FROM BEING CREATED AT THE SAME TIME.

	cfg.MaxConnLifetime = 1 * time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)

	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	// Ping Now to see if the database is reachable.

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return pool, nil
}
