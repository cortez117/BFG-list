// Package igdb asks IGDB about games and turns its answers into the small shapes
// the rest of BFG uses.
package igdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode"

	"golang.org/x/time/rate"
)

// DefaultBaseURL is where IGDB's API lives.
const DefaultBaseURL = "https://api.igdb.com/v4"

const coverURL = "https://images.igdb.com/igdb/image/upload/t_cover_big/%s.jpg"

// IGDB's limits: requests per second, and requests waiting for an answer.
const (
	requestsPerSecond = 4
	maxOpenRequests   = 8
)

// ErrNotFound means IGDB has no game with that id.
var ErrNotFound = errors.New("igdb: game not found")

// TokenSource supplies the access token. *twitch.TokenSource is one; tests use a
// fake. Go needs no "implements" line: having these methods is enough.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
	Invalidate(rejected string)
}

// SearchResult is one match for a search.
type SearchResult struct {
	IGDBID      int64   `json:"igdb_id"`
	Name        string  `json:"name"`
	ReleaseYear *int    `json:"release_year"` // a nil pointer becomes null
	CoverURL    *string `json:"cover_url"`
}

// Game is everything BFG wants to know about one game.
type Game struct {
	SearchResult               // embedded: its fields appear as part of Game
	Genres            []string `json:"genres"`
	Platforms         []string `json:"platforms"`
	TimeToBeatMinutes *int     `json:"time_to_beat_minutes"`
}

// Client talks to IGDB. It is safe to use from several requests at once.
type Client struct {
	clientID string
	baseURL  string
	tokens   TokenSource
	http     *http.Client
	limiter  *rate.Limiter
	open     chan struct{} // holds one item for each request in progress

	searches *cache[searchKey, []SearchResult]
	games    *cache[int64, Game]
}

type searchKey struct {
	query string
	limit int
}

// NewClient returns a client for the application with this client ID.
func NewClient(clientID, baseURL string, tokens TokenSource) *Client {
	return &Client{
		clientID: clientID,
		baseURL:  baseURL,
		tokens:   tokens,
		http:     &http.Client{Timeout: 10 * time.Second},
		// A burst of 1 spaces requests evenly. A larger burst could put more than
		// four into one second.
		limiter:  rate.NewLimiter(requestsPerSecond, 1),
		open:     make(chan struct{}, maxOpenRequests),
		searches: newCache[searchKey, []SearchResult](10*time.Minute, 200),
		games:    newCache[int64, Game](time.Hour, 500),
	}
}

// apiGame is a game as IGDB sends it.
type apiGame struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	FirstReleaseDate *int64 `json:"first_release_date"` // seconds since 1970
	Cover            *struct {
		ImageID string `json:"image_id"`
	} `json:"cover"`
	Genres    []named `json:"genres"`
	Platforms []named `json:"platforms"`
}

type named struct {
	Name string `json:"name"`
}

// Search returns up to limit games matching the text, best match first.
func (c *Client) Search(ctx context.Context, text string, limit int) ([]SearchResult, error) {
	key := searchKey{strings.ToLower(text), limit}
	if results, ok := c.searches.get(key); ok {
		return results, nil
	}

	// Leave out special editions (version_parent) and the game types that are not
	// something you would track a playthrough of: 5 mod and 14 update. DLC stays.
	query := fmt.Sprintf(
		"search %s; fields name,first_release_date,cover.image_id; where version_parent = null & game_type != (5,14); limit %d;",
		quote(text), limit)
	var games []apiGame
	if err := c.query(ctx, "games", query, &games); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(games)) // not nil, so no matches is [] and not null
	for _, g := range games {
		results = append(results, g.searchResult())
	}
	c.searches.put(key, results)
	return results, nil
}

// Game returns the details of one game, or ErrNotFound.
func (c *Client) Game(ctx context.Context, id int64) (Game, error) {
	if game, ok := c.games.get(id); ok {
		return game, nil
	}

	var games []apiGame
	query := fmt.Sprintf(
		"fields name,first_release_date,cover.image_id,genres.name,platforms.name; where id = %d;", id)
	if err := c.query(ctx, "games", query, &games); err != nil {
		return Game{}, err
	}
	if len(games) == 0 {
		return Game{}, ErrNotFound
	}

	// If this fails, so does the whole call. Answering "no time to beat" instead
	// would be wrong, and the wrong answer would be cached.
	minutes, err := c.timeToBeat(ctx, id)
	if err != nil {
		return Game{}, err
	}

	game := Game{
		SearchResult:      games[0].searchResult(),
		Genres:            names(games[0].Genres),
		Platforms:         names(games[0].Platforms),
		TimeToBeatMinutes: minutes,
	}
	c.games.put(id, game)
	return game, nil
}

// timeToBeat returns IGDB's "normally" time in minutes, or nil if it has none.
func (c *Client) timeToBeat(ctx context.Context, id int64) (*int, error) {
	var times []struct {
		Normally int `json:"normally"` // seconds
	}
	query := fmt.Sprintf("fields normally; where game_id = %d;", id)
	if err := c.query(ctx, "game_time_to_beats", query, &times); err != nil {
		return nil, err
	}
	if len(times) == 0 {
		return nil, nil
	}
	minutes := int(math.Round(float64(times[0].Normally) / 60))
	if minutes <= 0 {
		return nil, nil
	}
	return &minutes, nil
}

// query sends one request and decodes the answer into out. If IGDB rejects the
// token, it gets a new one and tries once more.
func (c *Client) query(ctx context.Context, endpoint, body string, out any) error {
	for attempt := 1; ; attempt++ {
		token, err := c.tokens.Token(ctx)
		if err != nil {
			return err
		}

		status, err := c.send(ctx, token, endpoint, body, out)
		switch {
		case err != nil:
			return fmt.Errorf("igdb: %s: %w", endpoint, err)
		case status == http.StatusOK:
			return nil
		case status == http.StatusUnauthorized && attempt == 1:
			c.tokens.Invalidate(token)
		default:
			return fmt.Errorf("igdb: %s: status %d", endpoint, status)
		}
	}
}

// send makes a single request within IGDB's limits. It decodes the answer only
// when the status is 200.
func (c *Client) send(ctx context.Context, token, endpoint, body string, out any) (int, error) {
	// Putting into a full channel blocks, so at most maxOpenRequests get past.
	select {
	case c.open <- struct{}{}:
		defer func() { <-c.open }()
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	// Wait for this request's turn.
	if err := c.limiter.Wait(ctx); err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/"+endpoint, strings.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Client-ID", c.clientID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return res.StatusCode, nil
	}
	return res.StatusCode, json.NewDecoder(res.Body).Decode(out)
}

// quote wraps text as a string in IGDB's query language. Without this, a quote
// mark in the text would end the string and the rest would be read as commands.
func quote(text string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(clean) + `"`
}

func (g apiGame) searchResult() SearchResult {
	result := SearchResult{IGDBID: g.ID, Name: g.Name}
	if g.FirstReleaseDate != nil {
		year := time.Unix(*g.FirstReleaseDate, 0).UTC().Year()
		result.ReleaseYear = &year
	}
	if g.Cover != nil && g.Cover.ImageID != "" {
		address := fmt.Sprintf(coverURL, g.Cover.ImageID)
		result.CoverURL = &address
	}
	return result
}

func names(items []named) []string {
	list := make([]string, 0, len(items))
	for _, item := range items {
		list = append(list, item.Name)
	}
	return list
}
