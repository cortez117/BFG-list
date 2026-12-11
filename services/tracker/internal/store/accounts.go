package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// SeededUserID is the account the first migrations create. The first person to
// sign up takes it over, so the games they entered before accounts existed are
// theirs.
const SeededUserID int64 = 1

// ErrUsernameTaken means another account has that name, in any capitals.
var ErrUsernameTaken = errors.New("username taken")

// User is who is logged in. The password hash is never part of it.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// SignUp makes an account, or takes over the seeded one if nobody has yet. The
// caller hashes the password first.
func (s *Store) SignUp(ctx context.Context, username, passwordHash string) (User, error) {
	var user User
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		claimed, err := q.ClaimSeededUser(ctx, sqlc.ClaimSeededUserParams{
			Username: username, PasswordHash: &passwordHash, SeededID: SeededUserID,
		})
		if err == nil {
			user = User(claimed) // the two structs have the same fields
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("claim seeded user: %w", err)
		}

		created, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: username, PasswordHash: &passwordHash})
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		user = User(created)
		return nil
	})

	// 23505 is Postgres' "unique violation": the name is in use.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrUsernameTaken
	}
	return user, err
}

// UserForLogin finds an account by username, ignoring capitals, and returns its
// password hash, which is nil for an account that has no password. It returns
// ErrNotFound if there is no such account.
func (s *Store) UserForLogin(ctx context.Context, username string) (User, *string, error) {
	row, err := s.queries.GetUserForLogin(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, nil, ErrNotFound
	}
	if err != nil {
		return User{}, nil, fmt.Errorf("get user for login: %w", err)
	}
	return User{ID: row.ID, Username: row.Username}, row.PasswordHash, nil
}

// CreateSession records a login. It also clears out sessions that have expired,
// which keeps the table small without a separate cleanup job.
func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := q.DeleteExpiredSessions(ctx); err != nil {
			return fmt.Errorf("delete expired sessions: %w", err)
		}
		err := q.CreateSession(ctx, sqlc.CreateSessionParams{TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt})
		if err != nil {
			return fmt.Errorf("insert session: %w", err)
		}
		return nil
	})
}

// UserForSession finds who a session token belongs to. It returns ErrNotFound if
// the token is unknown or has expired.
func (s *Store) UserForSession(ctx context.Context, tokenHash []byte) (User, error) {
	row, err := s.queries.GetSessionUser(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get session user: %w", err)
	}
	return User(row), nil
}

// DeleteSession ends a login. A session that is not there is not an error.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	if err := s.queries.DeleteSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
