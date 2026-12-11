package api

import (
	"net/http"
	"strings"
	"testing"
)

// The adding up is tested in the store. This checks that the endpoint gets the
// database's rows to it, including genres and the estimate.
func TestStats(t *testing.T) {
	router := newTestRouter(t)
	send(t, router, http.MethodPost, "/api/games", `{"name":"Timed","time_to_beat_minutes":600,"genre_ids":[1]}`)
	send(t, router, http.MethodPost, "/api/playthroughs",
		`{"game_id":1,"status":"completed","completed_on":"2025-03-01","rating":8.5}`)

	rec := send(t, router, http.MethodGet, "/api/stats", "")

	want := `{"completed":{"total":1,"by_year":[{"year":2025,"count":1}],"undated":0},` +
		`"ratings":{"average":8.5,"count":1},` +
		`"time_played":{"total":{"minutes":600,"estimated_minutes":600},"uncounted_completed":0,` +
		`"by_genre":[{"genre":{"id":1,"name":"Adventure"},"minutes":600,"estimated_minutes":600}]}}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want {
		t.Errorf("got %d %s", rec.Code, got)
	}
}
