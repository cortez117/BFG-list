// Package store is the database layer of tracker-service.
package store

import (
	"context"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cortez117/BFG-list/services/tracker/migrations"
)

// Open creates a connection pool and checks that the database answers.
// The caller must Close the pool when finished with it.
func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	// New does not connect yet, so ping to fail now rather than on the first request.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return pool, nil
}

// Migrate applies every migration that has not run yet. Goose records what it has
// applied in a table called goose_db_version, so calling this again is harmless.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	provider, closeDB, err := newProvider(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer closeDB()

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// newProvider sets up goose. Goose speaks the standard database/sql interface,
// so the pgx pool is wrapped in an adapter for it.
func newProvider(pool *pgxpool.Pool, files fs.FS) (*goose.Provider, func(), error) {
	db := stdlib.OpenDBFromPool(pool)
	closeDB := func() { _ = db.Close() }

	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		closeDB()
		return nil, nil, fmt.Errorf("set up migrations: %w", err)
	}
	return provider, closeDB, nil
}
