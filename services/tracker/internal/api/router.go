// Package api holds the HTTP layer of tracker-service.
package api

import (
	"log/slog"
	"net/http"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// handler holds what the request handlers need. Its methods are the handlers.
type handler struct {
	store  *store.Store
	igdb   IGDB
	logger *slog.Logger
}

// NewRouter returns the HTTP handler for tracker-service.
func NewRouter(st *store.Store, igdb IGDB, logger *slog.Logger) http.Handler {
	h := &handler{store: st, igdb: igdb, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	mux.HandleFunc("GET /api/playthroughs", h.listPlaythroughs)
	mux.HandleFunc("POST /api/playthroughs", h.createPlaythrough)
	mux.HandleFunc("GET /api/playthroughs/{id}", h.getPlaythrough)
	mux.HandleFunc("PATCH /api/playthroughs/{id}", h.updatePlaythrough)
	mux.HandleFunc("DELETE /api/playthroughs/{id}", h.deletePlaythrough)

	mux.HandleFunc("GET /api/playthroughs/{id}/notes", h.listNotes)
	mux.HandleFunc("POST /api/playthroughs/{id}/notes", h.createNote)
	mux.HandleFunc("PATCH /api/playthroughs/{id}/notes/{noteId}", h.updateNote)
	mux.HandleFunc("DELETE /api/playthroughs/{id}/notes/{noteId}", h.deleteNote)

	mux.HandleFunc("GET /api/games", h.listGames)
	mux.HandleFunc("POST /api/games", h.createGame)
	mux.HandleFunc("GET /api/games/search", h.searchGames)
	mux.HandleFunc("GET /api/games/{id}", h.getGame)
	mux.HandleFunc("PATCH /api/games/{id}", h.updateGame)
	mux.HandleFunc("DELETE /api/games/{id}", h.deleteGame)

	mux.HandleFunc("GET /api/genres", h.listGenres)
	mux.HandleFunc("GET /api/platforms", h.listPlatforms)

	mux.HandleFunc("GET /api/stats", h.getStats)

	mux.HandleFunc("POST /api/users", h.signUp)
	mux.HandleFunc("GET /api/users/me", h.me)
	mux.HandleFunc("POST /api/session", h.logIn)
	mux.HandleFunc("DELETE /api/session", h.logOut)

	// A request passes through these from the outside in: logged first, so that
	// the line also shows the 500 that recoverPanics sends.
	return logRequests(logger, recoverPanics(logger, jsonRoutingErrors(mux)))
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "tracker",
	})
}
