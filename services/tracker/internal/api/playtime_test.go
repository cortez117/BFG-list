package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestTimePlayed(t *testing.T) {
	router := newTestRouter(t)
	send(t, router, http.MethodPost, "/api/games", `{"name":"Timed","time_to_beat_minutes":600}`)

	// Each step builds on the one before, all on playthrough 1.
	steps := []struct {
		name, method, path, body string
		want                     string
	}{
		{"completed with nothing recorded is estimated", http.MethodPost, "/api/playthroughs",
			`{"game_id":1,"status":"completed"}`,
			`"minutes_played":null,"estimated_minutes_played":600`},
		{"a recorded time replaces the estimate", http.MethodPatch, "/api/playthroughs/1",
			`{"minutes_played":754}`,
			`"minutes_played":754,"estimated_minutes_played":null`},
		{"another change keeps the recorded time", http.MethodPatch, "/api/playthroughs/1",
			`{"status":"dropped"}`,
			`"minutes_played":754,"estimated_minutes_played":null`},
		{"an unfinished one is not estimated", http.MethodPatch, "/api/playthroughs/1",
			`{"minutes_played":null}`,
			`"minutes_played":null,"estimated_minutes_played":null`},
	}
	for _, step := range steps {
		rec := send(t, router, step.method, step.path, step.body)
		if !strings.Contains(rec.Body.String(), step.want) {
			t.Fatalf("%s: got %d %s", step.name, rec.Code, rec.Body)
		}
	}

	for _, body := range []string{`{"minutes_played":0}`, `{"minutes_played":1000001}`, `{"minutes_played":1.5}`} {
		if rec := send(t, router, http.MethodPatch, "/api/playthroughs/1", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d %s", body, rec.Code, rec.Body)
		}
	}
}
