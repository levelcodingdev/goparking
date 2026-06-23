package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// we create a pool of connections so that we have many connections availagle
// opening a postgresql connection is quite expensive so we need
// a way to avoid this, a pool a connections means that
// a request can use one connection, and then when it finishes
// the connection is returned back to the poll, and not closed
// and another request can use another available connection and so on
func NewPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = 20
	cfg.MinConns = 5
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
