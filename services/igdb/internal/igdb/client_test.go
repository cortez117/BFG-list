package igdb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/time/rate"

	"github.com/cortez117/BFG-list/services/igdb/internal/twitch"
)

type fakeTokens struct {
	issued int
	err    error
}

func (f *fakeTokens) Token(context.Context) (string, error) {
	return fmt.Sprintf("token-%d", f.issued+1), f.err
}

func (f *fakeTokens) Invalidate(string) { f.issued++ }

// call is one request the fake IGDB received.
type call struct{ path, query, auth, clientID string }

// fakeIGDB returns a client talking to a stand-in server. The answer function
// gives the status and body for each request.
func fakeIGDB(t *testing.T, answer func(c call) (int, string)) (*Client, *[]call) {
	t.Helper()
	var calls []call
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		c := call{r.URL.Path, string(body), r.Header.Get("Authorization"), r.Header.Get("Client-ID")}
		calls = append(calls, c)
		status, response := answer(c)
		w.WriteHeader(status)
		fmt.Fprint(w, response)
	}))
	t.Cleanup(server.Close)

	client := NewClient("my-id", server.URL, &fakeTokens{})
	client.limiter = rate.NewLimiter(rate.Inf, 1) // no waiting in tests
	return client, &calls
}

// 1488499200 is 3 March 2017.
const zelda = `{"id":7346,"name":"Breath of the Wild","first_release_date":1488499200,
	"cover":{"id":1,"image_id":"co3p2d"},
	"genres":[{"id":31,"name":"Adventure"},{"id":9,"name":"Puzzle"}],
	"platforms":[{"id":130,"name":"Nintendo Switch"}]}`

// answerZelda answers like IGDB does for one game, with the given times.
func answerZelda(times string) func(call) (int, string) {
	return func(c call) (int, string) {
		if c.path == "/game_time_to_beats" {
			return 200, times
		}
		return 200, "[" + zelda + "]"
	}
}

func ptr[T any](v T) *T { return &v }

func TestSearch(t *testing.T) {
	client, calls := fakeIGDB(t, func(call) (int, string) {
		return 200, "[" + zelda + `,{"id":2,"name":"Unknown Date"}]`
	})

	results, err := client.Search(context.Background(), "zelda", 5)
	if err != nil {
		t.Fatal(err)
	}

	want := []SearchResult{
		{7346, "Breath of the Wild", ptr(2017), ptr("https://images.igdb.com/igdb/image/upload/t_cover_big/co3p2d.jpg")},
		{2, "Unknown Date", nil, nil},
	}
	if !reflect.DeepEqual(results, want) {
		t.Errorf("results = %+v", results)
	}
	sent := (*calls)[0]
	wantQuery := `search "zelda"; fields name,first_release_date,cover.image_id; where version_parent = null & game_type != (5,14); limit 5;`
	if sent.path != "/games" || sent.query != wantQuery {
		t.Errorf("sent %s %q", sent.path, sent.query)
	}
	if sent.auth != "Bearer token-1" || sent.clientID != "my-id" {
		t.Errorf("headers = %q, %q", sent.auth, sent.clientID)
	}
}

func TestQuote(t *testing.T) {
	for text, want := range map[string]string{
		`zelda`:        `"zelda"`,
		`say "hi"; x`:  `"say \"hi\"; x"`,
		`back\`:        `"back\\"`,
		"two\nlines":   `"two lines"`,
		"Pokémon: ünï": `"Pokémon: ünï"`,
	} {
		if got := quote(text); got != want {
			t.Errorf("quote(%q) = %s, want %s", text, got, want)
		}
	}
}

func TestGame(t *testing.T) {
	client, calls := fakeIGDB(t, answerZelda(`[{"id":1,"normally":180090}]`))

	game, err := client.Game(context.Background(), 7346)
	if err != nil {
		t.Fatal(err)
	}

	if game.Name != "Breath of the Wild" || *game.ReleaseYear != 2017 {
		t.Errorf("game = %+v", game)
	}
	if !reflect.DeepEqual(game.Genres, []string{"Adventure", "Puzzle"}) ||
		!reflect.DeepEqual(game.Platforms, []string{"Nintendo Switch"}) {
		t.Errorf("genres %v, platforms %v", game.Genres, game.Platforms)
	}
	// 180090 seconds is 3001.5 minutes, which rounds up.
	if game.TimeToBeatMinutes == nil || *game.TimeToBeatMinutes != 3002 {
		t.Errorf("time to beat = %v, want 3002", game.TimeToBeatMinutes)
	}
	if got := (*calls)[1].query; got != "fields normally; where game_id = 7346;" {
		t.Errorf("time query = %q", got)
	}
}

func TestGameWithoutTimeToBeat(t *testing.T) {
	for _, times := range []string{`[]`, `[{"id":1,"hastily":3600}]`} {
		client, _ := fakeIGDB(t, answerZelda(times))

		game, err := client.Game(context.Background(), 7346)

		if err != nil || game.TimeToBeatMinutes != nil {
			t.Errorf("with %s: time = %v, err = %v, want nil and nil", times, game.TimeToBeatMinutes, err)
		}
	}
}

func TestGameNotFound(t *testing.T) {
	client, _ := fakeIGDB(t, func(call) (int, string) { return 200, `[]` })

	if _, err := client.Game(context.Background(), 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestAnswersAreCached(t *testing.T) {
	client, calls := fakeIGDB(t, answerZelda(`[]`))
	ctx := context.Background()

	for _, text := range []string{"zelda", "Zelda"} {
		if _, err := client.Search(ctx, text, 10); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := client.Game(ctx, 7346); err != nil {
			t.Fatal(err)
		}
	}

	if len(*calls) != 3 { // one search, then the game and its time
		t.Errorf("IGDB was asked %d times, want 3", len(*calls))
	}
}

func TestFailuresAreNotCached(t *testing.T) {
	failing := true
	client, _ := fakeIGDB(t, func(c call) (int, string) {
		if failing && c.path == "/game_time_to_beats" {
			return 500, ""
		}
		return answerZelda(`[{"normally":600}]`)(c)
	})

	if _, err := client.Game(context.Background(), 7346); err == nil {
		t.Fatal("want an error")
	}
	failing = false
	game, err := client.Game(context.Background(), 7346)
	if err != nil || game.TimeToBeatMinutes == nil {
		t.Errorf("second try: %+v, %v", game, err)
	}
}

func TestRejectedTokenIsReplacedOnce(t *testing.T) {
	client, calls := fakeIGDB(t, func(c call) (int, string) {
		if c.auth == "Bearer token-1" {
			return 401, ""
		}
		return 200, `[]`
	})

	if _, err := client.Search(context.Background(), "x", 10); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 2 || (*calls)[1].auth != "Bearer token-2" {
		t.Errorf("calls = %+v", *calls)
	}
}

func TestStatusErrors(t *testing.T) {
	for status, wantCalls := range map[int]int{401: 2, 429: 1, 500: 1} {
		client, calls := fakeIGDB(t, func(call) (int, string) { return status, "" })

		_, err := client.Search(context.Background(), "x", 10)

		if err == nil || !strings.Contains(err.Error(), fmt.Sprint("status ", status)) {
			t.Errorf("%d: err = %v", status, err)
		}
		if len(*calls) != wantCalls {
			t.Errorf("%d: %d calls, want %d", status, len(*calls), wantCalls)
		}
	}
}

func TestTokenErrorIsPassedOn(t *testing.T) {
	client := NewClient("", "http://unused.invalid", &fakeTokens{err: twitch.ErrNotConfigured})

	if _, err := client.Search(context.Background(), "x", 10); !errors.Is(err, twitch.ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}

func TestRequestsAreSpacedOut(t *testing.T) {
	client, _ := fakeIGDB(t, func(call) (int, string) { return 200, `[]` })
	client.limiter = rate.NewLimiter(20, 1) // one every 50ms, to keep the test quick

	start := time.Now()
	for i := range 4 {
		if _, err := client.Search(context.Background(), fmt.Sprint(i), 10); err != nil {
			t.Fatal(err)
		}
	}

	// The first goes at once and the other three wait their turn.
	if took := time.Since(start); took < 140*time.Millisecond {
		t.Errorf("four requests took %v, want at least 150ms", took)
	}
}

func TestCache(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	c := newCache[int, string](time.Minute, 2)
	c.now = func() time.Time { return now }

	c.put(1, "one")
	now = now.Add(30 * time.Second)
	c.put(2, "two")
	if got, ok := c.get(1); !ok || got != "one" {
		t.Errorf("get(1) = %q, %v", got, ok)
	}

	now = now.Add(30 * time.Second) // 1 expires, 2 has half a minute left
	if _, ok := c.get(1); ok {
		t.Error("1 should have expired")
	}
	c.put(3, "three") // full: the expired one makes way
	if _, ok := c.get(2); !ok {
		t.Error("2 should have been kept")
	}

	c.put(4, "four") // full with nothing expired: something must go
	if len(c.entries) != 2 {
		t.Errorf("%d entries, want 2", len(c.entries))
	}
}

// TestLiveIGDB asks the real IGDB a few things, to check that it still behaves as
// the fake above assumes. It only runs when asked for:
//
//	docker compose run --rm -e TWITCH_LIVE=1 igdb-test
func TestLiveIGDB(t *testing.T) {
	if os.Getenv("TWITCH_LIVE") == "" {
		t.Skip("set TWITCH_LIVE=1 to ask the real IGDB")
	}
	id, secret := os.Getenv("TWITCH_CLIENT_ID"), os.Getenv("TWITCH_CLIENT_SECRET")
	client := NewClient(id, DefaultBaseURL, twitch.NewTokenSource(id, secret, twitch.DefaultTokenURL))
	ctx := context.Background()

	results, err := client.Search(ctx, "Hollow Knight", 5)
	if err != nil || len(results) == 0 {
		t.Fatalf("search: %d results, %v", len(results), err)
	}
	for _, r := range results {
		t.Logf("found %d %q", r.IGDBID, r.Name)
	}

	// 14593 is the original game. A mod with the same name must not come first.
	if results[0].IGDBID != 14593 {
		t.Errorf("first result is %d, want 14593", results[0].IGDBID)
	}

	game, err := client.Game(ctx, results[0].IGDBID)
	if err != nil {
		t.Fatalf("game: %v", err)
	}
	if game.CoverURL == nil || game.ReleaseYear == nil || len(game.Genres) == 0 || len(game.Platforms) == 0 {
		t.Errorf("details are missing: %+v", game)
	} else {
		t.Logf("%s (%d), genres %v, platforms %v, cover %s", game.Name, *game.ReleaseYear, game.Genres, game.Platforms, *game.CoverURL)
	}
	if game.TimeToBeatMinutes != nil {
		t.Logf("time to beat: %d minutes", *game.TimeToBeatMinutes)
	}

	// DLC can be tracked on its own, so searching must find it. 170450 is one.
	dlc, err := client.Search(ctx, "The Witcher 3 Fool's Gold", 10)
	if err != nil || !slices.ContainsFunc(dlc, func(r SearchResult) bool { return r.IGDBID == 170450 }) {
		t.Errorf("DLC not found: %+v, %v", dlc, err)
	}

	// Quote marks and semicolons must be taken as text, not as part of the query.
	if _, err := client.Search(ctx, `a "quoted"; limit 500; \`, 5); err != nil {
		t.Errorf("search with special characters: %v", err)
	}
}
