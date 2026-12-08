package igdbservice

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, status int, body string, asked *string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if asked != nil {
			*asked = r.URL.RequestURI()
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return New(server.URL + "/")
}

func TestSearch(t *testing.T) {
	var asked string
	client := serve(t, 200, `[{"igdb_id":7,"name":"A","release_year":2020,"cover_url":null}]`, &asked)

	results, err := client.Search(context.Background(), "a & b")

	if err != nil || len(results) != 1 || results[0].IGDBID != 7 || *results[0].ReleaseYear != 2020 {
		t.Fatalf("results = %+v, err = %v", results, err)
	}
	if asked != "/search?q=a+%26+b" {
		t.Errorf("asked %q", asked)
	}
}

func TestGame(t *testing.T) {
	var asked string
	client := serve(t, 200, `{"igdb_id":7,"name":"A","genres":["Puzzle"],"platforms":["PC"],"time_to_beat_minutes":90}`, &asked)

	game, err := client.Game(context.Background(), 7)

	if err != nil || game.Name != "A" || game.Genres[0] != "Puzzle" || *game.TimeToBeatMinutes != 90 {
		t.Fatalf("game = %+v, err = %v", game, err)
	}
	if asked != "/games/7" {
		t.Errorf("asked %q", asked)
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()

	if _, err := serve(t, 404, "", nil).Game(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("404: err = %v, want ErrNotFound", err)
	}
	if _, err := serve(t, 404, "", nil).Search(ctx, "x"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("404 on search: err = %v, want another error", err)
	}
	for _, status := range []int{502, 503} {
		if _, err := serve(t, status, "", nil).Game(ctx, 1); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("%d: err = %v, want another error", status, err)
		}
	}
	if _, err := New("http://127.0.0.1:1").Game(ctx, 1); err == nil {
		t.Error("want an error when nothing is listening")
	}
}
