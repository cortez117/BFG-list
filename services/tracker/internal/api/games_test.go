package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const fullGame = `{
	"name": "  Example Game ",
	"cover_url": "https://example.com/cover.jpg",
	"release_year": 2025,
	"time_to_beat_minutes": 2400,
	"genre_ids": [2, 1, 2]
}`

// createTestGame adds a game through the API and returns it.
func createTestGame(t *testing.T, router http.Handler, body string) store.Game {
	t.Helper()
	return decode[store.Game](t, send(t, router, http.MethodPost, "/api/games", body), http.StatusCreated)
}

func TestListGamesWhenEmpty(t *testing.T) {
	router := newTestRouter(t)

	rec := send(t, router, http.MethodGet, "/api/games", "")

	// An empty list must be [], not null, so clients can always loop over it.
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
		t.Errorf("got %d %s, want 200 []", rec.Code, got)
	}
}

func TestCreateAndGetGame(t *testing.T) {
	router := newTestRouter(t)

	rec := send(t, router, http.MethodPost, "/api/games", fullGame)
	created := decode[store.Game](t, rec, http.StatusCreated)

	if got := rec.Header().Get("Location"); got != "/api/games/1" {
		t.Errorf("Location = %q, want /api/games/1", got)
	}
	if created.Name != "Example Game" {
		t.Errorf("name = %q, want it trimmed", created.Name)
	}
	if len(created.Genres) != 2 {
		t.Errorf("genres = %+v, want 2 (repeats removed)", created.Genres)
	}
	if created.TimeToBeatSource == nil || *created.TimeToBeatSource != store.SourceManual {
		t.Errorf("time_to_beat_source = %v, want manual", created.TimeToBeatSource)
	}
	if created.IGDBID != nil {
		t.Errorf("igdb_id = %d, want null for a manual game", *created.IGDBID)
	}

	fetched := decode[store.Game](t, send(t, router, http.MethodGet, "/api/games/1", ""), http.StatusOK)
	if fetched.Name != created.Name || len(fetched.Genres) != 2 || *fetched.ReleaseYear != 2025 {
		t.Errorf("fetched %+v, want the created game %+v", fetched, created)
	}
}

func TestCreateMinimalGame(t *testing.T) {
	router := newTestRouter(t)

	game := createTestGame(t, router, `{"name": "Just a name"}`)

	if game.CoverURL != nil || game.ReleaseYear != nil || game.TimeToBeatMinutes != nil || game.TimeToBeatSource != nil {
		t.Errorf("optional fields should be null, got %+v", game)
	}
	if game.Genres == nil || len(game.Genres) != 0 {
		t.Errorf("genres = %#v, want an empty list", game.Genres)
	}
}

func TestListGamesSortsByName(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, `{"name": "beta"}`)
	createTestGame(t, router, `{"name": "Alpha", "genre_ids": [1]}`)

	games := decode[[]store.Game](t, send(t, router, http.MethodGet, "/api/games", ""), http.StatusOK)

	if len(games) != 2 || games[0].Name != "Alpha" || games[1].Name != "beta" {
		t.Fatalf("games = %+v, want Alpha then beta", games)
	}
	if len(games[0].Genres) != 1 || len(games[1].Genres) != 0 {
		t.Errorf("genres attached to the wrong games: %+v", games)
	}
}

func TestGameRequestErrors(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, `{"name": "Existing"}`)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"missing name", "POST", "/api/games", `{}`, 400},
		{"blank name", "POST", "/api/games", `{"name": "   "}`, 400},
		{"zero character in name", "POST", "/api/games", `{"name": "a\u0000b"}`, 400},
		{"name too long", "POST", "/api/games", `{"name": "` + strings.Repeat("a", 201) + `"}`, 400},
		{"empty body", "POST", "/api/games", "", 400},
		{"broken JSON", "POST", "/api/games", `{"name":`, 400},
		{"two values", "POST", "/api/games", `{"name": "a"}{"name": "b"}`, 400},
		{"unknown field", "POST", "/api/games", `{"name": "a", "colour": "red"}`, 400},
		{"cannot set igdb_id", "POST", "/api/games", `{"name": "a", "igdb_id": 5}`, 400},
		{"wrong type", "POST", "/api/games", `{"name": 5}`, 400},
		{"script cover URL", "POST", "/api/games", `{"name": "a", "cover_url": "javascript:alert(1)"}`, 400},
		{"year too early", "POST", "/api/games", `{"name": "a", "release_year": 1900}`, 400},
		{"year overflows column", "POST", "/api/games", `{"name": "a", "release_year": 99999}`, 400},
		{"zero time to beat", "POST", "/api/games", `{"name": "a", "time_to_beat_minutes": 0}`, 400},
		{"unknown genre", "POST", "/api/games", `{"name": "a", "genre_ids": [9999]}`, 400},
		{"body too large", "POST", "/api/games", `{"name": "` + strings.Repeat("a", maxBodyBytes) + `"}`, 413},
		{"non-numeric id", "GET", "/api/games/abc", "", 400},
		{"zero id", "GET", "/api/games/0", "", 400},
		{"missing game", "GET", "/api/games/999", "", 404},
		{"patch missing game", "PATCH", "/api/games/999", `{"name": "a"}`, 404},
		{"patch null name", "PATCH", "/api/games/1", `{"name": null}`, 400},
		{"patch null genres", "PATCH", "/api/games/1", `{"genre_ids": null}`, 400},
		{"patch wrong type", "PATCH", "/api/games/1", `{"release_year": "soon"}`, 400},
		{"delete non-numeric id", "DELETE", "/api/games/abc", "", 400},
		{"delete missing game", "DELETE", "/api/games/999", "", 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, router, tt.method, tt.path, tt.body)

			body := decode[errorBody](t, rec, tt.wantStatus)
			if body.Error.Code == "" || body.Error.Message == "" {
				t.Errorf("error body is incomplete: %+v", body)
			}
		})
	}

	// None of the rejected requests may have saved anything.
	games := decode[[]store.Game](t, send(t, router, http.MethodGet, "/api/games", ""), http.StatusOK)
	if len(games) != 1 || games[0].Name != "Existing" {
		t.Errorf("games = %+v, want only the original", games)
	}
}

func TestDeleteGame(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, fullGame)
	createTestGame(t, router, `{"name": "Keep me", "genre_ids": [1]}`)

	// Give each game a playthrough with one note.
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	createTestPlaythrough(t, router, `{"game_id": 2}`)
	execSQL(t, pool, "INSERT INTO playthrough_notes (playthrough_id, body) SELECT id, 'a note' FROM playthroughs")

	rec := send(t, router, http.MethodDelete, "/api/games/1", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete = %d %q, want 204 with no body", rec.Code, rec.Body)
	}

	decode[errorBody](t, send(t, router, http.MethodGet, "/api/games/1", ""), http.StatusNotFound)
	decode[errorBody](t, send(t, router, http.MethodDelete, "/api/games/1", ""), http.StatusNotFound)

	// Only the other game's data may remain.
	for _, table := range []string{"game_genres", "playthroughs", "playthrough_notes"} {
		if count := countRows(t, pool, table); count != 1 {
			t.Errorf("%s has %d rows, want 1", table, count)
		}
	}
	games := decode[[]store.Game](t, send(t, router, http.MethodGet, "/api/games", ""), http.StatusOK)
	if len(games) != 1 || games[0].Name != "Keep me" || len(games[0].Genres) != 1 {
		t.Errorf("games = %+v, want only the other game, unchanged", games)
	}
}

func TestUpdateGame(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, fullGame)

	patch := func(t *testing.T, body string) store.Game {
		t.Helper()
		return decode[store.Game](t, send(t, router, http.MethodPatch, "/api/games/1", body), http.StatusOK)
	}

	t.Run("absent fields are kept", func(t *testing.T) {
		game := patch(t, `{"name": "Renamed"}`)

		if game.Name != "Renamed" || game.CoverURL == nil || game.ReleaseYear == nil ||
			game.TimeToBeatMinutes == nil || len(game.Genres) != 2 {
			t.Errorf("only the name should change, got %+v", game)
		}
	})

	t.Run("genres are replaced", func(t *testing.T) {
		game := patch(t, `{"genre_ids": [3]}`)

		if len(game.Genres) != 1 || game.Genres[0].ID != 3 {
			t.Errorf("genres = %+v, want only id 3", game.Genres)
		}
	})

	t.Run("a failed update changes nothing", func(t *testing.T) {
		rec := send(t, router, http.MethodPatch, "/api/games/1", `{"name": "Should not stick", "genre_ids": [9999]}`)
		decode[errorBody](t, rec, http.StatusBadRequest)

		game := decode[store.Game](t, send(t, router, http.MethodGet, "/api/games/1", ""), http.StatusOK)
		if game.Name != "Renamed" || len(game.Genres) != 1 {
			t.Errorf("the transaction should have rolled back, got %+v", game)
		}
	})

	t.Run("null clears values", func(t *testing.T) {
		game := patch(t, `{"cover_url": null, "release_year": null, "time_to_beat_minutes": null, "genre_ids": []}`)

		if game.CoverURL != nil || game.ReleaseYear != nil || game.TimeToBeatMinutes != nil ||
			game.TimeToBeatSource != nil || len(game.Genres) != 0 {
			t.Errorf("values should be cleared, got %+v", game)
		}
	})

	t.Run("a typed-in time to beat is marked manual", func(t *testing.T) {
		game := patch(t, `{"time_to_beat_minutes": 600}`)

		if game.TimeToBeatMinutes == nil || *game.TimeToBeatMinutes != 600 ||
			game.TimeToBeatSource == nil || *game.TimeToBeatSource != store.SourceManual {
			t.Errorf("want 600 minutes from a manual source, got %+v", game)
		}
	})
}

func TestOtherUsersGamesAreHidden(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	mine := createTestGame(t, router, `{"name": "Mine"}`)
	execSQL(t, pool, `INSERT INTO users (username) VALUES ('second');
		INSERT INTO games (user_id, name) VALUES (2, 'Theirs')`)

	list := decode[[]store.Game](t, send(t, router, http.MethodGet, "/api/games", ""), http.StatusOK)
	if len(list) != 1 || list[0].ID != mine.ID {
		t.Errorf("list = %+v, want only my game", list)
	}
	// To this user the other game does not exist.
	for _, request := range []struct{ method, body string }{
		{http.MethodGet, ""},
		{http.MethodPatch, `{"name": "Taken"}`},
		{http.MethodDelete, ""},
	} {
		decode[errorBody](t, send(t, router, request.method, "/api/games/2", request.body), http.StatusNotFound)
	}
	// Nor can a playthrough be recorded against it.
	rec := send(t, router, http.MethodPost, "/api/playthroughs", `{"game_id": 2}`)
	if body := decode[errorBody](t, rec, http.StatusBadRequest); !strings.Contains(body.Error.Message, "not one of your games") {
		t.Errorf("message = %q", body.Error.Message)
	}

	var name string
	if err := pool.QueryRow(context.Background(), "SELECT name FROM games WHERE id = 2").Scan(&name); err != nil || name != "Theirs" {
		t.Errorf("their game is now %q, %v", name, err)
	}
}
