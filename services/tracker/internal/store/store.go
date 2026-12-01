package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Errors the API layer can recognise with errors.Is and turn into HTTP statuses.
var (
	ErrNotFound        = errors.New("not found")
	ErrUnknownGenre    = errors.New("unknown genre")
	ErrUnknownGame     = errors.New("unknown game")
	ErrUnknownPlatform = errors.New("unknown platform")
	ErrNoteNotFound    = errors.New("note not found")
)

// Store reads and writes the tracker's data. It hides the generated sqlc types,
// so the rest of the service does not depend on how the tables are queried.
type Store struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

// New returns a Store that uses the given connection pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, queries: sqlc.New(pool)}
}

// inTx runs fn inside a database transaction. The transaction is committed if fn
// returns nil and rolled back otherwise, so a half-finished change is never saved.
func (s *Store) inTx(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(s.queries.WithTx(tx))
	})
}
