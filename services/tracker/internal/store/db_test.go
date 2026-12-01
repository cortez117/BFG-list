// The _test suffix on the package name lets this file import testdb, which
// itself imports store. Inside package store that would be an import cycle.
package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
	"github.com/cortez117/BFG-list/services/tracker/internal/testdb"
)

func TestMigrateSeedsData(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var username string
	if err := pool.QueryRow(ctx, "SELECT username FROM users WHERE id = 1").Scan(&username); err != nil {
		t.Fatalf("read seeded user 1: %v", err)
	}

	for _, table := range []string{"platforms", "genres"} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count == 0 {
			t.Errorf("%s was not seeded", table)
		}
	}

	// The next generated user id must not collide with the seeded one.
	var id int64
	if err := pool.QueryRow(ctx, "INSERT INTO users (username) VALUES ('second') RETURNING id").Scan(&id); err != nil {
		t.Fatalf("insert second user: %v", err)
	}
	if id != 2 {
		t.Errorf("second user id = %d, want 2", id)
	}
}

func TestMigrateTwice(t *testing.T) {
	pool := testdb.New(t) // migrates once

	if err := store.Migrate(context.Background(), pool); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
}

func TestSchemaConstraints(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "INSERT INTO games (name) VALUES ('Test Game')"); err != nil {
		t.Fatalf("insert game: %v", err)
	}

	// A table-driven test: one slice of cases, one loop. Common in Go.
	// Every statement here breaks a rule, so the database must reject it.
	tests := []struct {
		name string
		sql  string
	}{
		{"rating above 10", "INSERT INTO playthroughs (user_id, game_id, rating) VALUES (1, 1, 10.1)"},
		{"rating below 0", "INSERT INTO playthroughs (user_id, game_id, rating) VALUES (1, 1, -1)"},
		{"unknown status", "INSERT INTO playthroughs (user_id, game_id, status) VALUES (1, 1, 'paused')"},
		{"completed before started", "INSERT INTO playthroughs (user_id, game_id, started_on, completed_on) VALUES (1, 1, '2026-02-01', '2026-01-01')"},
		{"unknown game", "INSERT INTO playthroughs (user_id, game_id) VALUES (1, 999)"},
		{"zero time to beat", "INSERT INTO games (name, time_to_beat_minutes) VALUES ('Bad', 0)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, tt.sql)

			// Postgres error codes starting with 23 mean a constraint was violated.
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code[:2] != "23" {
				t.Errorf("error = %v, want a constraint violation", err)
			}
		})
	}
}

// The Down sections are easy to forget about until you need one, so test them.
func TestMigrateDownAndUp(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	if err := store.RollbackAll(ctx, pool); err != nil {
		t.Fatalf("roll back: %v", err)
	}
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
}
