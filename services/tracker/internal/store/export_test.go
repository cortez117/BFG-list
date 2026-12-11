// This file is part of package store, but because its name ends in _test.go it
// only exists in test builds. It exposes internals to the tests in db_test.go.
// "export_test.go" is the conventional name for this Go idiom.
package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cortez117/BFG-list/services/tracker/migrations"
)

// RollbackAll undoes every migration.
func RollbackAll(ctx context.Context, pool *pgxpool.Pool) error {
	provider, closeDB, err := newProvider(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer closeDB()

	_, err = provider.DownTo(ctx, 0)
	return err
}

// RollbackTo undoes the migrations after the given version.
func RollbackTo(ctx context.Context, pool *pgxpool.Pool, version int64) error {
	provider, closeDB, err := newProvider(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer closeDB()

	_, err = provider.DownTo(ctx, version)
	return err
}
