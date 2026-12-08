package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cortez117/BFG-list/services/igdb/internal/igdb"
	"github.com/cortez117/BFG-list/services/igdb/internal/twitch"
)

// fakeSource records what it was asked and answers with what the test set.
type fakeSource struct {
	text  string
	limit int
	id    int64
	err   error
}

func (f *fakeSource) Search(_ context.Context, text string, limit int) ([]igdb.SearchResult, error) {
	f.text, f.limit = text, limit
	return []igdb.SearchResult{{IGDBID: 7, Name: "Example"}}, f.err
}

func (f *fakeSource) Game(_ context.Context, id int64) (igdb.Game, error) {
	f.id = id
	return igdb.Game{
		SearchResult: igdb.SearchResult{IGDBID: id, Name: "Example"},
		Genres:       []string{"Puzzle"},
		Platforms:    []string{},
	}, f.err
}

func get(source Source, target string) (int, string) {
	rec := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	NewRouter(source, logger).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestHealth(t *testing.T) {
	if code, _ := get(&fakeSource{}, "/health"); code != http.StatusOK {
		t.Fatalf("GET /health = %d, want %d", code, http.StatusOK)
	}
}

func TestSearch(t *testing.T) {
	source := &fakeSource{}

	code, body := get(source, "/search?q=+hollow+knight+")

	want := `[{"igdb_id":7,"name":"Example","release_year":null,"cover_url":null}]`
	if code != 200 || body != want {
		t.Errorf("got %d %s", code, body)
	}
	if source.text != "hollow knight" || source.limit != 10 {
		t.Errorf("asked for %q, limit %d", source.text, source.limit)
	}

	get(source, "/search?q=x&limit=50")
	if source.limit != 50 {
		t.Errorf("limit = %d, want 50", source.limit)
	}
}

func TestGame(t *testing.T) {
	source := &fakeSource{}

	code, body := get(source, "/games/42")

	want := `{"igdb_id":42,"name":"Example","release_year":null,"cover_url":null,` +
		`"genres":["Puzzle"],"platforms":[],"time_to_beat_minutes":null}`
	if code != 200 || body != want {
		t.Errorf("got %d %s", code, body)
	}
}

func TestBadRequests(t *testing.T) {
	for _, target := range []string{
		"/search", "/search?q=%20", "/search?q=" + strings.Repeat("a", 101),
		"/search?q=x&limit=0", "/search?q=x&limit=51", "/search?q=x&limit=ten",
		"/games/abc", "/games/0", "/games/-1",
	} {
		if code, body := get(&fakeSource{}, target); code != 400 || !strings.Contains(body, `"bad_request"`) {
			t.Errorf("%s: got %d %s", target, code, body)
		}
	}
}

func TestSourceErrors(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{igdb.ErrNotFound, 404, "not_found"},
		{twitch.ErrNotConfigured, 503, "not_configured"},
		{errors.New("private detail"), 502, "upstream_error"},
	}
	for _, tt := range tests {
		for _, target := range []string{"/search?q=x", "/games/1"} {
			code, body := get(&fakeSource{err: tt.err}, target)

			if code != tt.status || !strings.Contains(body, `"`+tt.code+`"`) {
				t.Errorf("%s with %v: got %d %s", target, tt.err, code, body)
			}
			if strings.Contains(body, "private detail") {
				t.Error("the response shows internal details")
			}
		}
	}
}
