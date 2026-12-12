package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const notesPath = "/api/playthroughs/1/notes"

// newNotesRouter returns a router with one game and one playthrough of it.
func newNotesRouter(t *testing.T) http.Handler {
	t.Helper()
	router := newTestRouter(t)
	createTestGame(t, router, `{"name": "Game"}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`)
	return router
}

// createTestNote adds a note to playthrough 1 through the API.
func createTestNote(t *testing.T, router http.Handler, body string) store.Note {
	t.Helper()
	return decode[store.Note](t, send(t, router, http.MethodPost, notesPath, body), http.StatusCreated)
}

// listTestNotes returns playthrough 1's notes; query is "" or starts with "?".
func listTestNotes(t *testing.T, router http.Handler, query string) []store.Note {
	t.Helper()
	return decode[[]store.Note](t, send(t, router, http.MethodGet, notesPath+query, ""), http.StatusOK)
}

// bodies joins the notes' text, which makes their order easy to compare.
func bodies(notes []store.Note) string {
	var texts []string
	for _, note := range notes {
		texts = append(texts, note.Body)
	}
	return strings.Join(texts, ", ")
}

func TestListNotesWhenEmpty(t *testing.T) {
	router := newNotesRouter(t)

	rec := send(t, router, http.MethodGet, notesPath, "")

	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
		t.Errorf("got %d %s, want 200 []", rec.Code, got)
	}
}

func TestCreateNoteDefaultsToNow(t *testing.T) {
	router := newNotesRouter(t)
	// A second either side allows for the database keeping less precision.
	earliest := time.Now().Add(-time.Second)

	note := createTestNote(t, router, `{"body": "  First session.\nGood start.  "}`)

	if note.ID != 1 || note.Body != "First session.\nGood start." {
		t.Errorf("note = %+v, want id 1 with the ends trimmed", note)
	}
	if note.NotedAt.Before(earliest) || note.NotedAt.After(time.Now().Add(time.Second)) {
		t.Errorf("noted_at = %v, want about now", note.NotedAt)
	}
}

func TestListNotesInDateOrder(t *testing.T) {
	router := newNotesRouter(t)
	createTestNote(t, router, `{"body": "today"}`)
	backdated := createTestNote(t, router, `{"body": "backdated", "noted_at": "2026-09-03T23:10:00+02:00"}`)

	if got := backdated.NotedAt.Format(time.RFC3339); got != "2026-09-03T21:10:00Z" {
		t.Errorf("noted_at = %s, want it converted to UTC", got)
	}
	for query, want := range map[string]string{
		"":            "backdated, today",
		"?order=asc":  "backdated, today",
		"?order=desc": "today, backdated",
	} {
		if got := bodies(listTestNotes(t, router, query)); got != want {
			t.Errorf("notes%s = %q, want %q", query, got, want)
		}
	}

	// The playthrough shows the same log, and the list counts it.
	p := decode[store.PlaythroughDetail](t, send(t, router, http.MethodGet, "/api/playthroughs/1", ""), http.StatusOK)
	if got := bodies(p.Notes); got != "backdated, today" {
		t.Errorf("playthrough notes = %q", got)
	}
	list := decode[[]store.PlaythroughSummary](t, send(t, router, http.MethodGet, "/api/playthroughs", ""), http.StatusOK)
	if len(list) != 1 || list[0].NotesCount != 2 {
		t.Errorf("list = %+v, want a notes_count of 2", list)
	}
}

func TestUpdateNote(t *testing.T) {
	router := newNotesRouter(t)
	createTestNote(t, router, `{"body": "first", "noted_at": "2026-01-01T10:00:00Z"}`)
	createTestNote(t, router, `{"body": "second", "noted_at": "2026-01-02T10:00:00Z"}`)

	patch := func(t *testing.T, body string) store.Note {
		t.Helper()
		rec := send(t, router, http.MethodPatch, notesPath+"/1", body)
		return decode[store.Note](t, rec, http.StatusOK)
	}

	t.Run("new text keeps the date", func(t *testing.T) {
		note := patch(t, `{"body": "edited"}`)

		if note.Body != "edited" || note.NotedAt.Format(time.RFC3339) != "2026-01-01T10:00:00Z" {
			t.Errorf("note = %+v, want new text and the old date", note)
		}
	})

	t.Run("new date keeps the text and reorders", func(t *testing.T) {
		note := patch(t, `{"noted_at": "2026-01-03T10:00:00Z"}`)

		if note.Body != "edited" {
			t.Errorf("body = %q, want it kept", note.Body)
		}
		if got := bodies(listTestNotes(t, router, "")); got != "second, edited" {
			t.Errorf("notes = %q, want second then edited", got)
		}
	})
}

func TestDeleteNote(t *testing.T) {
	router := newNotesRouter(t)
	createTestNote(t, router, `{"body": "goes"}`)
	createTestNote(t, router, `{"body": "stays"}`)

	rec := send(t, router, http.MethodDelete, notesPath+"/1", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete = %d %q, want 204 with no body", rec.Code, rec.Body)
	}

	decode[errorBody](t, send(t, router, http.MethodDelete, notesPath+"/1", ""), http.StatusNotFound)
	if got := bodies(listTestNotes(t, router, "")); got != "stays" {
		t.Errorf("notes = %q, want only the other one", got)
	}
}

func TestNoteRequestErrors(t *testing.T) {
	router := newNotesRouter(t)
	createTestNote(t, router, `{"body": "original", "noted_at": "2026-01-01T10:00:00Z"}`)
	createTestPlaythrough(t, router, `{"game_id": 1}`) // playthrough 2 has no notes
	before := send(t, router, http.MethodGet, notesPath, "").Body.String()

	const one, other = notesPath + "/1", "/api/playthroughs/2/notes/1"
	type testCase struct {
		name        string
		method      string
		path        string
		body        string
		wantStatus  int
		wantMessage string
	}
	tests := []testCase{
		{"missing body", "POST", notesPath, `{}`, 400, "body is required"},
		{"blank body", "POST", notesPath, `{"body": " \n "}`, 400, "body is required"},
		{"null body", "POST", notesPath, `{"body": null}`, 400, "body cannot be null"},
		{"body too long", "POST", notesPath, `{"body": "` + strings.Repeat("a", maxNoteLength+1) + `"}`, 400, "at most"},
		{"zero character", "POST", notesPath, `{"body": "a\u0000b"}`, 400, "zero character"},
		{"null date", "POST", notesPath, `{"body": "a", "noted_at": null}`, 400, "noted_at cannot be null"},
		{"date without time", "POST", notesPath, `{"body": "a", "noted_at": "2026-01-01"}`, 400, "time zone"},
		{"time without zone", "POST", notesPath, `{"body": "a", "noted_at": "2026-01-01T10:00:00"}`, 400, "time zone"},
		{"date out of range", "POST", notesPath, `{"body": "a", "noted_at": "0026-01-01T10:00:00Z"}`, 400, "between the years"},
		{"unknown field", "POST", notesPath, `{"body": "a", "title": "b"}`, 400, "unknown field"},
		{"patch blank body", "PATCH", one, `{"body": ""}`, 400, "body is required"},
		{"patch bad date", "PATCH", one, `{"noted_at": "yesterday"}`, 400, "noted_at"},
		{"bad order", "GET", notesPath + "?order=newest", "", 400, "order must be"},
		{"unknown parameter", "GET", notesPath + "?sort=body", "", 400, "unknown query parameter"},
		{"non-numeric note id", "PATCH", notesPath + "/abc", `{"body": "a"}`, 400, "noteId must be"},
		{"patch missing note", "PATCH", notesPath + "/999", `{"body": "a"}`, 404, "note 999 not found"},
		{"delete missing note", "DELETE", notesPath + "/999", "", 404, "note 999 not found"},
		{"patch through another playthrough", "PATCH", other, `{"body": "a"}`, 404, "note 1 not found"},
		{"delete through another playthrough", "DELETE", other, "", 404, "note 1 not found"},
	}
	// All four endpoints on a playthrough that does not exist.
	for _, request := range []struct{ method, path, body string }{
		{"GET", "/api/playthroughs/999/notes", ""},
		{"POST", "/api/playthroughs/999/notes", `{"body": "a"}`},
		{"PATCH", "/api/playthroughs/999/notes/1", `{"body": "a"}`},
		{"DELETE", "/api/playthroughs/999/notes/1", ""},
	} {
		tests = append(tests, testCase{request.method + " missing playthrough",
			request.method, request.path, request.body, 404, "playthrough 999 not found"})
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
	if after := send(t, router, http.MethodGet, notesPath, "").Body.String(); after != before {
		t.Errorf("notes changed:\nbefore %s\nafter  %s", before, after)
	}
	if got := decode[[]store.Note](t, send(t, router, http.MethodGet, "/api/playthroughs/2/notes", ""), http.StatusOK); len(got) != 0 {
		t.Errorf("playthrough 2 notes = %+v, want none", got)
	}
}

func TestOtherUsersNotesAreHidden(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	createTestGame(t, router, `{"name": "Game"}`)
	execSQL(t, pool, `INSERT INTO users (username) VALUES ('second');
		INSERT INTO games (user_id, name) VALUES (2, 'Theirs');
		INSERT INTO playthroughs (user_id, game_id) VALUES (2, 2);
		INSERT INTO playthrough_notes (playthrough_id, body) VALUES (1, 'private')`)

	for _, request := range []struct{ method, path, body string }{
		{http.MethodGet, notesPath, ""},
		{http.MethodPost, notesPath, `{"body": "intruder"}`},
		{http.MethodPatch, notesPath + "/1", `{"body": "intruder"}`},
		{http.MethodDelete, notesPath + "/1", ""},
	} {
		t.Run(request.method, func(t *testing.T) {
			rec := send(t, router, request.method, request.path, request.body)

			decode[errorBody](t, rec, http.StatusNotFound)
			if strings.Contains(rec.Body.String(), "private") {
				t.Errorf("the note leaked: %s", rec.Body)
			}
		})
	}

	// The note is still there, alone and unchanged.
	var summary string
	query := "SELECT count(*) || ' ' || min(body) FROM playthrough_notes"
	if err := pool.QueryRow(t.Context(), query).Scan(&summary); err != nil {
		t.Fatalf("read notes: %v", err)
	}
	if summary != "1 private" {
		t.Errorf("count and text = %q, want %q", summary, "1 private")
	}
}
