// Package igdbservice is the tracker's client for igdb-service, the only part of
// BFG that talks to IGDB.
package igdbservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrNotFound means IGDB has no game with that id. Every other error means no
// answer could be had: the service is down, not set up, or IGDB itself failed.
var ErrNotFound = errors.New("igdbservice: game not found")

// SearchResult is one match for a search, as igdb-service sends it.
type SearchResult struct {
	IGDBID      int64   `json:"igdb_id"`
	Name        string  `json:"name"`
	ReleaseYear *int    `json:"release_year"`
	CoverURL    *string `json:"cover_url"`
}

// Game is the details of one game. Platforms are also sent, but the tracker does
// not keep them: a platform belongs to a playthrough, not to a game.
type Game struct {
	SearchResult
	Genres            []string `json:"genres"`
	TimeToBeatMinutes *int     `json:"time_to_beat_minutes"`
}

// Client calls igdb-service.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a client for the service at baseURL.
func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		// Without a limit, a stuck service would leave requests waiting for ever.
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

// Search returns the games matching the text, best match first.
func (c *Client) Search(ctx context.Context, text string) ([]SearchResult, error) {
	var results []SearchResult
	err := c.get(ctx, "/search?"+url.Values{"q": {text}}.Encode(), &results)
	if errors.Is(err, ErrNotFound) {
		// A search finding nothing is an empty list, so a 404 here means the
		// address is wrong. Do not report it as a missing game.
		err = errors.New("igdbservice: no search endpoint at " + c.baseURL)
	}
	return results, err
}

// Game returns one game by its IGDB id, or ErrNotFound.
func (c *Client) Game(ctx context.Context, igdbID int64) (Game, error) {
	var game Game
	err := c.get(ctx, "/games/"+strconv.FormatInt(igdbID, 10), &game)
	return game, err
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("igdbservice: %w", err)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("igdbservice: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return fmt.Errorf("igdbservice: read answer: %w", err)
		}
		return nil
	case http.StatusNotFound:
		return ErrNotFound
	default:
		return fmt.Errorf("igdbservice: status %d", res.StatusCode)
	}
}
