package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cortez117/BFG-list/services/tracker/internal/auth"
	"github.com/cortez117/BFG-list/services/tracker/internal/store"
	"github.com/cortez117/BFG-list/services/tracker/internal/testdb"
)

// newTestRouter returns the real router backed by its own empty database. Its
// requests are logged in as the seeded user 1 unless they bring a cookie of
// their own, so tests can focus on what they check.
func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	router, _ := newTestRouterAndDB(t)
	return router
}

// newTestRouterAndDB also returns the database, for tests that need to set up or
// check rows that no endpoint reaches.
func newTestRouterAndDB(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	return loggedInAsSeededUser(t, pool, NewRouter(store.New(pool), nil, discardLogger())), pool
}

// newBareRouterAndDB is the real router with nobody logged in, for the tests of
// logging in and of being refused.
func newBareRouterAndDB(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	return NewRouter(store.New(pool), nil, discardLogger()), pool
}

// loggedInAsSeededUser gives user 1 a session straight in the database, and
// returns a handler that adds that session's cookie to every request that has
// none. The seeded user has no password until someone signs up, so the login
// endpoint cannot be used for this.
func loggedInAsSeededUser(t *testing.T, pool *pgxpool.Pool, next http.Handler) http.Handler {
	t.Helper()
	const token = "test-session-of-user-1"
	execSQL(t, pool, fmt.Sprintf(
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ('\\x%x', 1, now() + interval '1 day')",
		auth.HashToken(token)))
	cookie := &http.Cookie{Name: sessionCookie, Value: token}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie(sessionCookie); err != nil {
			r.AddCookie(cookie)
		}
		next.ServeHTTP(w, r)
	})
}

// discardLogger keeps test output free of log lines.
func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// execSQL runs setup statements against the test database.
func execSQL(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql); err != nil {
		t.Fatalf("setup SQL: %v", err)
	}
}

// countRows returns how many rows a table has.
func countRows(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return count
}

// send makes a request against the router without opening a network port.
func send(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, reader))
	return rec
}

// decode checks the status code and parses the JSON response into a T.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) T {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, wantStatus, rec.Body)
	}
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not valid JSON: %v; body: %s", err, rec.Body)
	}
	return out
}

func TestHealth(t *testing.T) {
	// Health needs no database.
	router := NewRouter(nil, nil, discardLogger())

	rec := send(t, router, http.MethodGet, "/health", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRoutingErrorsUseTheErrorFormat(t *testing.T) {
	router := NewRouter(nil, nil, discardLogger())

	t.Run("unknown path", func(t *testing.T) {
		rec := send(t, router, http.MethodGet, "/api/nothing", "")

		body := decode[errorBody](t, rec, http.StatusNotFound)
		if body.Error.Code != "not_found" {
			t.Errorf("code = %q, want not_found", body.Error.Code)
		}
	})

	t.Run("wrong method", func(t *testing.T) {
		rec := send(t, router, http.MethodDelete, "/api/genres", "")

		body := decode[errorBody](t, rec, http.StatusMethodNotAllowed)
		if body.Error.Code != "method_not_allowed" {
			t.Errorf("code = %q, want method_not_allowed", body.Error.Code)
		}
		if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
			t.Errorf("Allow header = %q, want it to list GET", allow)
		}
	})
}

func TestLookups(t *testing.T) {
	router := newTestRouter(t)

	genres := decode[[]store.Genre](t, send(t, router, http.MethodGet, "/api/genres", ""), http.StatusOK)
	if len(genres) == 0 || genres[0].ID == 0 || genres[0].Name == "" {
		t.Errorf("genres = %+v, want the seeded list", genres)
	}

	platforms := decode[[]store.Platform](t, send(t, router, http.MethodGet, "/api/platforms", ""), http.StatusOK)
	if len(platforms) == 0 || platforms[0].ID == 0 || platforms[0].Name == "" {
		t.Errorf("platforms = %+v, want the seeded list", platforms)
	}
}
