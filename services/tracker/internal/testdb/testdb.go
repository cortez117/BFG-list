// Package testdb gives each test its own empty, migrated Postgres database.
package testdb

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// EnvVar names the Postgres server to test against.
const EnvVar = "TEST_DATABASE_URL"

// defaultURL is the Postgres from docker-compose.yml, as seen from your machine.
const defaultURL = "postgres://bfg:bfg@localhost:5433/bfg?sslmode=disable"

// New creates a throwaway database, runs the migrations on it, and returns a
// pool connected to it. The database is dropped when the test finishes.
//
// It fails the test, rather than skipping it, when Postgres is unreachable, so
// that a passing run always means the database tests really ran.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper() // report failures at the caller's line, not in here
	ctx := context.Background()

	serverURL := os.Getenv(EnvVar)
	if serverURL == "" {
		serverURL = defaultURL
	}

	admin, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		t.Fatalf("connect to test Postgres (is `docker compose up -d postgres` running?): %v", err)
	}
	// Cleanup functions run last-in, first-out: this one runs after the database is dropped.
	t.Cleanup(func() { _ = admin.Close(ctx) })

	name := fmt.Sprintf("bfg_test_%d", rand.Uint64())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database %s: %v", name, err)
		}
	})

	testURL, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse %s: %v", EnvVar, err)
	}
	testURL.Path = "/" + name

	pool, err := store.Open(ctx, testURL.String())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return pool
}
