// Package api holds the HTTP layer of igdb-service.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/cortez117/BFG-list/services/igdb/internal/igdb"
	"github.com/cortez117/BFG-list/services/igdb/internal/twitch"
)

const (
	defaultLimit = 10
	maxLimit     = 50
	maxQuery     = 100 // characters
)

// Source is where game information comes from. *igdb.Client is one; tests use a
// fake.
type Source interface {
	Search(ctx context.Context, text string, limit int) ([]igdb.SearchResult, error)
	Game(ctx context.Context, id int64) (igdb.Game, error)
}

type handlers struct {
	source Source
	logger *slog.Logger
}

// NewRouter returns the HTTP handler for igdb-service.
func NewRouter(source Source, logger *slog.Logger) http.Handler {
	h := &handlers{source, logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /search", h.search)
	mux.HandleFunc("GET /games/{igdbId}", h.game)
	return mux
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "igdb"})
}

func (h *handlers) search(w http.ResponseWriter, r *http.Request) {
	text := strings.TrimSpace(r.URL.Query().Get("q"))
	if text == "" || utf8.RuneCountInString(text) > maxQuery {
		writeError(w, http.StatusBadRequest, "bad_request", "q must be 1 to 100 characters")
		return
	}
	limit := defaultLimit
	if given := r.URL.Query().Get("limit"); given != "" {
		n, err := strconv.Atoi(given)
		if err != nil || n < 1 || n > maxLimit {
			writeError(w, http.StatusBadRequest, "bad_request", "limit must be a number from 1 to 50")
			return
		}
		limit = n
	}

	results, err := h.source.Search(r.Context(), text, limit)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (h *handlers) game(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("igdbId"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "bad_request", "the game id must be a positive number")
		return
	}

	game, err := h.source.Game(r.Context(), id)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, game)
}

// fail answers for an error from the source. The details are logged here rather
// than sent, since the caller can do nothing with them.
func (h *handlers) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, igdb.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "IGDB has no game with that id")
	case errors.Is(err, twitch.ErrNotConfigured):
		writeError(w, http.StatusServiceUnavailable, "not_configured", "IGDB credentials are not set up")
	default:
		h.logger.Error("IGDB request failed", "err", err)
		writeError(w, http.StatusBadGateway, "upstream_error", "could not get an answer from IGDB")
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status) // headers must be set before this call
	_ = json.NewEncoder(w).Encode(body)
}

// writeError uses the same error format as tracker-service.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
