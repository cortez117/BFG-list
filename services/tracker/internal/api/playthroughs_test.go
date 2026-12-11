package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// fullPlaythrough needs game 1 to exist.
const fullPlaythrough = `{
	"game_id": 1,
	"platform_id": 1,
	"status": "completed",
	"started_on": "2026-09-01",
	"completed_on": "2026-10-15",
	"rating": 8.7,
	"final_thoughts": "  Best of the year.  "
}`

// createTestPlaythrough adds a playthrough through the API and returns it.
func createTestPlaythrough(t *testing.T, router http.Handler, body string) store.PlaythroughDetail {
	t.Helper()
	rec := send(t, router, http.MethodPost, "/api/playthroughs", body)
	return decode[store.PlaythroughDetail](t, rec, http.StatusCreated)
}

func TestListPlaythroughsWhenEmpty(t *testing.T) {
	router := newTestRouter(t)

	rec := send(t, router, http.MethodGet, "/api/playthroughs", "")

	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
		t.Errorf("got %d %s, want 200 []", rec.Code, got)
	}
}

func TestCreateAndGetPlaythrough(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, fullGame)

	rec := send(t, router, http.MethodPost, "/api/playthroughs", fullPlaythrough)
	created := decode[store.PlaythroughDetail](t, rec, http.StatusCreated)

	if got := rec.Header().Get("Location"); got != "/api/playthroughs/1" {
		t.Errorf("Location = %q, want /api/playthroughs/1", got)
	}
	if created.Platform == nil || created.Platform.ID != 1 || created.Platform.Name == "" {
		t.Errorf("platform = %+v, want id 1 with its name", created.Platform)
	}
	if created.Rating == nil || *created.Rating != 8.7 {
		t.Errorf("rating = %v, want 8.7", created.Rating)
	}
	if created.FinalThoughts == nil || *created.FinalThoughts != "Best of the year." {
		t.Errorf("final_thoughts = %v, want it trimmed", created.FinalThoughts)
	}
	if created.Game.Name != "Example Game" || len(created.Game.Genres) != 2 {
		t.Errorf("game = %+v, want the whole game with its genres", created.Game)
	}

	// Check the exact JSON text, which decoding into a struct would hide.
	body := send(t, router, http.MethodGet, "/api/playthroughs/1", "").Body.String()
	for _, want := range []string{`"started_on":"2026-09-01"`, `"completed_on":"2026-10-15"`, `"rating":8.7`, `"notes":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("response is missing %s: %s", want, body)
		}
	}
	if strings.Contains(body, "notes_count") {
		t.Errorf("a single playthrough should not have notes_count: %s", body)
	}
}

func TestCreateMinimalPlaythrough(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, `{"name": "Just a name"}`)

	p := createTestPlaythrough(t, router, `{"game_id": 1}`)

	if p.Status != store.StatusBacklog {
		t.Errorf("status = %q, want backlog", p.Status)
	}
	if p.Platform != nil || p.StartedOn != nil || p.CompletedOn != nil || p.Rating != nil || p.FinalThoughts != nil {
		t.Errorf("optional fields should be null, got %+v", p)
	}
}

func TestListPlaythroughs(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "First", "genre_ids": [1]}`)
	createTestGame(t, router, `{"name": "Second"}`)
	createTestPlaythrough(t, router, `{"game_id": 1, "platform_id": 1}`)
	createTestPlaythrough(t, router, `{"game_id": 2}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`) // a replay is allowed
	execSQL(t, pool, "INSERT INTO playthrough_notes (playthrough_id, body) VALUES (1, 'one'), (1, 'two'), (3, 'three')")

	rec := send(t, router, http.MethodGet, "/api/playthroughs", "")
	list := decode[[]store.PlaythroughSummary](t, rec, http.StatusOK)

	if len(list) != 3 || list[0].ID != 3 || list[1].ID != 2 || list[2].ID != 1 {
		t.Fatalf("list = %+v, want ids 3, 2, 1 (newest first)", list)
	}
	for i, want := range []struct {
		game   string
		genres int
		notes  int64
	}{{"First", 1, 1}, {"Second", 0, 0}, {"First", 1, 2}} {
		got := list[i]
		if got.Game.Name != want.game || len(got.Game.Genres) != want.genres || got.NotesCount != want.notes {
			t.Errorf("item %d = %+v, want %+v", i, got, want)
		}
	}
	if list[2].Platform == nil || list[1].Platform != nil {
		t.Errorf("platforms attached to the wrong items: %+v", list)
	}
	if strings.Contains(rec.Body.String(), `"notes":`) {
		t.Errorf("the list should not include note bodies: %s", rec.Body)
	}
}

func TestGetPlaythroughIncludesNotesOldestFirst(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "Game"}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	execSQL(t, pool, `INSERT INTO playthrough_notes (playthrough_id, noted_at, body) VALUES
		(1, '2026-09-20T22:45:00Z', 'later'),
		(1, '2026-09-03T23:10:00+02:00', 'earlier'),
		(2, '2026-09-01T00:00:00Z', 'someone else''s entry')`)

	rec := send(t, router, http.MethodGet, "/api/playthroughs/1", "")
	p := decode[store.PlaythroughDetail](t, rec, http.StatusOK)

	if len(p.Notes) != 2 || p.Notes[0].Body != "earlier" || p.Notes[1].Body != "later" {
		t.Fatalf("notes = %+v, want earlier then later", p.Notes)
	}
	if want := `"noted_at":"2026-09-03T21:10:00Z"`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("times should be in UTC, missing %s: %s", want, rec.Body)
	}
}

func TestPlaythroughRequestErrors(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, `{"name": "Game"}`)
	createTestPlaythrough(t, router, `{"game_id": 1, "started_on": "2026-05-01"}`)
	before := send(t, router, http.MethodGet, "/api/playthroughs", "").Body.String()

	const list, one = "/api/playthroughs", "/api/playthroughs/1"
	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		wantStatus  int
		wantMessage string // part of the error message
	}{
		{"missing game_id", "POST", list, `{}`, 400, "game_id or igdb_id is required"},
		{"unknown game", "POST", list, `{"game_id": 999}`, 400, "not one of your games"},
		{"unknown platform", "POST", list, `{"game_id": 1, "platform_id": 999}`, 400, "not a platform"},
		{"unknown status", "POST", list, `{"game_id": 1, "status": "paused"}`, 400, "status must be one of"},
		{"null status", "POST", list, `{"game_id": 1, "status": null}`, 400, "status cannot be null"},
		{"wrong date format", "POST", list, `{"game_id": 1, "started_on": "01/09/2026"}`, 400, "started_on"},
		{"impossible date", "POST", list, `{"game_id": 1, "completed_on": "2026-02-30"}`, 400, "completed_on"},
		{"date out of range", "POST", list, `{"game_id": 1, "started_on": "0026-09-01"}`, 400, "between the years"},
		{"completed before started", "POST", list, `{"game_id": 1, "started_on": "2026-02-01", "completed_on": "2026-01-31"}`, 400, "cannot be before"},
		{"rating too high", "POST", list, `{"game_id": 1, "rating": 10.1}`, 400, "between 0 and 10"},
		{"rating too low", "POST", list, `{"game_id": 1, "rating": -0.5}`, 400, "between 0 and 10"},
		{"rating too precise", "POST", list, `{"game_id": 1, "rating": 8.25}`, 400, "one decimal"},
		{"rating as text", "POST", list, `{"game_id": 1, "rating": "great"}`, 400, "wrong type"},
		{"thoughts too long", "POST", list, `{"game_id": 1, "final_thoughts": "` + strings.Repeat("a", maxFinalThoughtsLength+1) + `"}`, 400, "at most"},
		{"zero character in thoughts", "POST", list, `{"game_id": 1, "final_thoughts": "a\u0000b"}`, 400, "zero character"},
		{"non-numeric id", "GET", "/api/playthroughs/abc", "", 400, "id must be"},
		{"missing playthrough", "GET", "/api/playthroughs/999", "", 404, "playthrough 999 not found"},
		{"patch missing playthrough", "PATCH", "/api/playthroughs/999", `{"rating": 5}`, 404, "not found"},
		{"patch unknown game", "PATCH", one, `{"game_id": 999}`, 400, "not one of your games"},
		{"patch null game", "PATCH", one, `{"game_id": null}`, 400, "game_id cannot be null"},
		{"patch zero game", "PATCH", one, `{"game_id": 0}`, 400, "positive whole number"},
		{"patch unknown platform", "PATCH", one, `{"platform_id": 999}`, 400, "not a platform"},
		{"patch contradicts stored date", "PATCH", one, `{"completed_on": "2026-04-30"}`, 400, "cannot be before"},
		{"delete missing playthrough", "DELETE", "/api/playthroughs/999", "", 404, "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, router, tt.method, tt.path, tt.body)

			body := decode[errorBody](t, rec, tt.wantStatus)
			if !strings.Contains(body.Error.Message, tt.wantMessage) {
				t.Errorf("message = %q, want it to mention %q", body.Error.Message, tt.wantMessage)
			}
		})
	}

	// None of the rejected requests may have saved or changed anything.
	if after := send(t, router, http.MethodGet, "/api/playthroughs", "").Body.String(); after != before {
		t.Errorf("data changed:\nbefore %s\nafter  %s", before, after)
	}
}

func TestUpdatePlaythrough(t *testing.T) {
	router := newTestRouter(t)
	createTestGame(t, router, fullGame)
	createTestPlaythrough(t, router, fullPlaythrough)

	patch := func(t *testing.T, body string) store.PlaythroughDetail {
		t.Helper()
		rec := send(t, router, http.MethodPatch, "/api/playthroughs/1", body)
		return decode[store.PlaythroughDetail](t, rec, http.StatusOK)
	}

	t.Run("absent fields are kept", func(t *testing.T) {
		p := patch(t, `{"rating": 0}`)

		if p.Rating == nil || *p.Rating != 0 {
			t.Errorf("rating = %v, want 0 (a real rating, not null)", p.Rating)
		}
		if p.Status != store.StatusCompleted || p.Platform == nil || p.StartedOn == nil ||
			p.CompletedOn == nil || p.FinalThoughts == nil {
			t.Errorf("only the rating should change, got %+v", p)
		}
	})

	t.Run("platform and status change", func(t *testing.T) {
		p := patch(t, `{"platform_id": 2, "status": "dropped"}`)

		if p.Platform == nil || p.Platform.ID != 2 || p.Status != store.StatusDropped {
			t.Errorf("got %+v, want platform 2 and dropped", p)
		}
	})

	t.Run("started and completed on the same day", func(t *testing.T) {
		p := patch(t, `{"completed_on": "2026-09-01"}`)

		if p.CompletedOn == nil || !p.CompletedOn.Equal(p.StartedOn.Time) {
			t.Errorf("dates = %v to %v, want the same day", p.StartedOn, p.CompletedOn)
		}
	})

	t.Run("null and blank text clear values", func(t *testing.T) {
		p := patch(t, `{"platform_id": null, "started_on": null, "completed_on": null, "rating": null, "final_thoughts": "  "}`)

		if p.Platform != nil || p.StartedOn != nil || p.CompletedOn != nil || p.Rating != nil || p.FinalThoughts != nil {
			t.Errorf("values should be cleared, got %+v", p)
		}
	})
}

// Fixing a wrongly picked game must keep everything recorded about the run, even
// if the wrong game is then deleted.
func TestMovePlaythroughToAnotherGame(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "Wrong"}`)
	createTestGame(t, router, `{"name": "Right", "genre_ids": [1]}`)
	createTestPlaythrough(t, router, `{"game_id": 1, "platform_id": 1, "rating": 7}`)
	execSQL(t, pool, "INSERT INTO playthrough_notes (playthrough_id, body) VALUES (1, 'keep me')")

	rec := send(t, router, http.MethodPatch, "/api/playthroughs/1", `{"game_id": 2}`)
	moved := decode[store.PlaythroughDetail](t, rec, http.StatusOK)

	if moved.Game.ID != 2 || moved.Game.Name != "Right" || len(moved.Game.Genres) != 1 {
		t.Errorf("game = %+v, want game 2 with its genre", moved.Game)
	}

	if rec := send(t, router, http.MethodDelete, "/api/games/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete the wrong game = %d, want 204", rec.Code)
	}
	kept := decode[store.PlaythroughDetail](t, send(t, router, http.MethodGet, "/api/playthroughs/1", ""), http.StatusOK)
	if kept.Platform == nil || kept.Rating == nil || *kept.Rating != 7 || len(kept.Notes) != 1 {
		t.Errorf("got %+v, want the platform, rating and note kept", kept)
	}
}

func TestDeletePlaythrough(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "Game"}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	execSQL(t, pool, "INSERT INTO playthrough_notes (playthrough_id, body) VALUES (1, 'goes'), (2, 'stays')")

	rec := send(t, router, http.MethodDelete, "/api/playthroughs/1", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete = %d %q, want 204 with no body", rec.Code, rec.Body)
	}

	decode[errorBody](t, send(t, router, http.MethodGet, "/api/playthroughs/1", ""), http.StatusNotFound)
	for table, want := range map[string]int{"games": 1, "playthroughs": 1, "playthrough_notes": 1} {
		if got := countRows(t, pool, table); got != want {
			t.Errorf("%s has %d rows, want %d", table, got, want)
		}
	}
}

func TestOtherUsersPlaythroughsAreHidden(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "Game"}`)
	execSQL(t, pool, `INSERT INTO users (username) VALUES ('second');
		INSERT INTO games (user_id, name) VALUES (2, 'Theirs');
		INSERT INTO playthroughs (user_id, game_id) VALUES (2, 2)`)

	list := decode[[]store.PlaythroughSummary](t, send(t, router, http.MethodGet, "/api/playthroughs", ""), http.StatusOK)
	if len(list) != 0 {
		t.Errorf("list = %+v, want it empty", list)
	}
	// To this user the playthrough does not exist.
	decode[errorBody](t, send(t, router, http.MethodGet, "/api/playthroughs/1", ""), http.StatusNotFound)
	decode[errorBody](t, send(t, router, http.MethodPatch, "/api/playthroughs/1", `{"rating": 1}`), http.StatusNotFound)
	decode[errorBody](t, send(t, router, http.MethodDelete, "/api/playthroughs/1", ""), http.StatusNotFound)

	if got := countRows(t, pool, "playthroughs"); got != 1 {
		t.Errorf("playthroughs has %d rows, want 1", got)
	}
}
