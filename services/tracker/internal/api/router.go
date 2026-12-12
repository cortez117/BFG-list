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

	// Everything that touches a user's data, or spends IGDB quota, needs a
	// login. Only /health and the four account routes below are open to anyone.
	login := h.requireLogin

	mux.HandleFunc("GET /api/playthroughs", login(h.listPlaythroughs))
	mux.HandleFunc("POST /api/playthroughs", login(h.createPlaythrough))
	mux.HandleFunc("GET /api/playthroughs/{id}", login(h.getPlaythrough))
	mux.HandleFunc("PATCH /api/playthroughs/{id}", login(h.updatePlaythrough))
	mux.HandleFunc("DELETE /api/playthroughs/{id}", login(h.deletePlaythrough))

	mux.HandleFunc("GET /api/playthroughs/{id}/notes", login(h.listNotes))
	mux.HandleFunc("POST /api/playthroughs/{id}/notes", login(h.createNote))
	mux.HandleFunc("PATCH /api/playthroughs/{id}/notes/{noteId}", login(h.updateNote))
	mux.HandleFunc("DELETE /api/playthroughs/{id}/notes/{noteId}", login(h.deleteNote))

	mux.HandleFunc("GET /api/games", login(h.listGames))
	mux.HandleFunc("POST /api/games", login(h.createGame))
	mux.HandleFunc("GET /api/games/search", login(h.searchGames))
	mux.HandleFunc("GET /api/games/{id}", login(h.getGame))
	mux.HandleFunc("PATCH /api/games/{id}", login(h.updateGame))
	mux.HandleFunc("DELETE /api/games/{id}", login(h.deleteGame))

	mux.HandleFunc("GET /api/genres", login(h.listGenres))
	mux.HandleFunc("GET /api/platforms", login(h.listPlatforms))

	mux.HandleFunc("GET /api/stats", login(h.getStats))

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
