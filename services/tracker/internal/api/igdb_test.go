package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cortez117/BFG-list/services/tracker/internal/igdbservice"
	"github.com/cortez117/BFG-list/services/tracker/internal/store"
	"github.com/cortez117/BFG-list/services/tracker/internal/testdb"
)

// fakeIGDB knows one game, with id 100. Set err to make it fail, as when
// igdb-service is down.
type fakeIGDB struct {
	game    igdbservice.Game
	err     error
	lookups int
}

func (f *fakeIGDB) Search(context.Context, string) ([]igdbservice.SearchResult, error) {
	return []igdbservice.SearchResult{f.game.SearchResult, {IGDBID: 200, Name: "Another"}}, f.err
}

func (f *fakeIGDB) Game(_ context.Context, id int64) (igdbservice.Game, error) {
	f.lookups++
	if f.err != nil {
		return igdbservice.Game{}, f.err
	}
	if id != f.game.IGDBID {
		return igdbservice.Game{}, igdbservice.ErrNotFound
	}
	return f.game, nil
}

func newIGDBRouter(t *testing.T) (http.Handler, *fakeIGDB, *pgxpool.Pool) {
	t.Helper()
	year, minutes, cover := 2017, 2172, "https://example.com/cover.jpg"
	fake := &fakeIGDB{game: igdbservice.Game{
		SearchResult:      igdbservice.SearchResult{IGDBID: 100, Name: "Imported", ReleaseYear: &year, CoverURL: &cover},
		Genres:            []string{"Platform", "Brand New Genre"},
		TimeToBeatMinutes: &minutes,
	}}
	pool := testdb.New(t)
	return NewRouter(store.New(pool), fake, discardLogger()), fake, pool
}

func TestImportGame(t *testing.T) {
	router, fake, pool := newIGDBRouter(t)
	genresBefore := countRows(t, pool, "genres")

	game := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100}`), http.StatusCreated)

	if game.Name != "Imported" || *game.IGDBID != 100 || *game.ReleaseYear != 2017 || game.CoverURL == nil {
		t.Errorf("game = %+v", game)
	}
	if *game.TimeToBeatMinutes != 2172 || *game.TimeToBeatSource != store.SourceIGDB {
		t.Errorf("time to beat = %v from %v", game.TimeToBeatMinutes, game.TimeToBeatSource)
	}
	if len(game.Genres) != 2 || game.Genres[0].Name != "Brand New Genre" || game.Genres[1].Name != "Platform" {
		t.Errorf("genres = %+v", game.Genres)
	}
	if got := countRows(t, pool, "genres"); got != genresBefore+1 {
		t.Errorf("genres went from %d to %d, want one more", genresBefore, got)
	}

	// Asking again gives the same game, without needing IGDB.
	fake.err = errors.New("down")
	again := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100}`), http.StatusOK)
	if again.ID != game.ID || countRows(t, pool, "games") != 1 || fake.lookups != 1 {
		t.Errorf("second import: id %d, %d lookups", again.ID, fake.lookups)
	}
}

func TestImportGameWithUnusableDetails(t *testing.T) {
	router, fake, _ := newIGDBRouter(t)
	year := 1900
	fake.game.Name = strings.Repeat("é", 250)
	fake.game.ReleaseYear = &year
	fake.game.TimeToBeatMinutes = nil

	game := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100}`), http.StatusCreated)

	if len([]rune(game.Name)) != maxNameLength || game.ReleaseYear != nil ||
		game.TimeToBeatMinutes != nil || game.TimeToBeatSource != nil {
		t.Errorf("game = %+v", game)
	}
}

func TestPlaythroughImportsItsGame(t *testing.T) {
	router, _, pool := newIGDBRouter(t)

	for range 2 { // the second playthrough reuses the game
		created := decode[store.PlaythroughDetail](t,
			send(t, router, http.MethodPost, "/api/playthroughs", `{"igdb_id":100,"status":"playing"}`),
			http.StatusCreated)
		if created.Game.Name != "Imported" || created.Status != "playing" {
			t.Errorf("playthrough = %+v", created)
		}
	}
	if games, runs := countRows(t, pool, "games"), countRows(t, pool, "playthroughs"); games != 1 || runs != 2 {
		t.Errorf("%d games and %d playthroughs, want 1 and 2", games, runs)
	}
}

func TestFailedImportLeavesNothingBehind(t *testing.T) {
	router, fake, pool := newIGDBRouter(t)
	genresBefore := countRows(t, pool, "genres")

	for _, body := range []string{
		`{"igdb_id":100,"platform_id":9999}`, // found out only when saving
		`{"igdb_id":100,"rating":11}`,
		`{"igdb_id":100,"game_id":1}`,
		`{"igdb_id":0}`,
		`{"igdb_id":999}`,
	} {
		rec := send(t, router, http.MethodPost, "/api/playthroughs", body)
		decode[errorBody](t, rec, http.StatusBadRequest)
	}
	decode[errorBody](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100,"name":"Mine"}`), http.StatusBadRequest)

	if countRows(t, pool, "games") != 0 || countRows(t, pool, "genres") != genresBefore {
		t.Error("a failed request added something")
	}
	if fake.lookups != 2 { // the unknown platform and the unknown game
		t.Errorf("IGDB was asked %d times, want 2", fake.lookups)
	}
}

func TestSearchMarksGamesInTheCatalog(t *testing.T) {
	router, _, _ := newIGDBRouter(t)
	game := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100}`), http.StatusCreated)

	results := decode[[]searchResult](t, send(t, router, http.MethodGet, "/api/games/search?q=imp", ""), http.StatusOK)

	if len(results) != 2 || results[0].GameID == nil || *results[0].GameID != game.ID || results[1].GameID != nil {
		t.Errorf("results = %+v", results)
	}
}

func TestSearchNeedsText(t *testing.T) {
	router := NewRouter(nil, nil, discardLogger()) // rejected before anything is used
	for _, path := range []string{
		"/api/games/search", "/api/games/search?q=+", "/api/games/search?q=" + strings.Repeat("a", 101),
		"/api/games/search?q=a&q=b", "/api/games/search?q=a&limit=5",
	} {
		decode[errorBody](t, send(t, router, http.MethodGet, path, ""), http.StatusBadRequest)
	}
}

func TestEverythingElseWorksWhenIGDBIsDown(t *testing.T) {
	router, fake, _ := newIGDBRouter(t)
	fake.err = errors.New("connection refused: secret-host")

	for _, rec := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/games/search?q=x", ""},
		{http.MethodPost, "/api/games", `{"igdb_id":100}`},
		{http.MethodPost, "/api/playthroughs", `{"igdb_id":100}`},
	} {
		response := send(t, router, rec.method, rec.path, rec.body)
		body := decode[errorBody](t, response, http.StatusBadGateway)
		if body.Error.Code != "upstream_error" || strings.Contains(body.Error.Message, "secret-host") {
			t.Errorf("%s %s: %+v", rec.method, rec.path, body)
		}
	}

	game := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"name":"By Hand"}`), http.StatusCreated)
	decode[store.PlaythroughDetail](t,
		send(t, router, http.MethodPost, "/api/playthroughs", `{"game_id":`+itoa(game.ID)+`}`), http.StatusCreated)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// Another user having a game from IGDB does not make it mine: I get my own copy,
// and search shows only what I have.
func TestIGDBGamesAreKeptPerUser(t *testing.T) {
	router, _, pool := newIGDBRouter(t)
	execSQL(t, pool, `INSERT INTO users (username) VALUES ('second');
		INSERT INTO games (user_id, igdb_id, name) VALUES (2, 100, 'Their copy')`)

	before := decode[[]searchResult](t, send(t, router, http.MethodGet, "/api/games/search?q=imp", ""), http.StatusOK)
	if before[0].GameID != nil {
		t.Errorf("search shows their game as mine: %+v", before[0])
	}

	game := decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", `{"igdb_id":100}`), http.StatusCreated)

	if game.ID == 1 || game.Name != "Imported" {
		t.Errorf("got %+v, want my own new copy", game)
	}
	if got := countRows(t, pool, "games"); got != 2 {
		t.Errorf("games has %d rows, want 2", got)
	}
}
