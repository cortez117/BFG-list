package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// Limits on what a game may contain.
const (
	maxNameLength        = 200
	maxTimeToBeatMinutes = 1_000_000
)

// createGameRequest is the body of POST /api/games. Give either a name, with any
// of the other details, or just an igdb_id to import the game from IGDB.
type createGameRequest struct {
	IGDBID            *int64  `json:"igdb_id"`
	Name              string  `json:"name"`
	CoverURL          *string `json:"cover_url"`
	ReleaseYear       *int    `json:"release_year"`
	TimeToBeatMinutes *int    `json:"time_to_beat_minutes"`
	GenreIDs          []int64 `json:"genre_ids"`
}

// updateGameRequest is the body of PATCH /api/games/{id}. Every field is optional.
type updateGameRequest struct {
	Name              optional[string]  `json:"name"`
	CoverURL          optional[string]  `json:"cover_url"`
	ReleaseYear       optional[int]     `json:"release_year"`
	TimeToBeatMinutes optional[int]     `json:"time_to_beat_minutes"`
	GenreIDs          optional[[]int64] `json:"genre_ids"`
}

func (h *handler) listGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.store.ListGames(r.Context(), currentUserID)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, games)
}

func (h *handler) getGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	game, err := h.store.GetGame(r.Context(), currentUserID, id)
	if err != nil {
		h.gameError(w, r, id, err)
		return
	}
	writeJSON(w, http.StatusOK, game)
}

func (h *handler) createGame(w http.ResponseWriter, r *http.Request) {
	var req createGameRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.IGDBID != nil {
		h.createImportedGame(w, r, req)
		return
	}

	fields := store.GameFields{
		Name:              req.Name,
		CoverURL:          req.CoverURL,
		ReleaseYear:       req.ReleaseYear,
		TimeToBeatMinutes: req.TimeToBeatMinutes,
		TimeToBeatSource:  sourceFor(req.TimeToBeatMinutes),
		GenreIDs:          req.GenreIDs,
	}
	if err := validateGame(&fields); err != nil {
		badRequest(w, err.Error())
		return
	}

	game, err := h.store.CreateGame(r.Context(), currentUserID, fields)
	if err != nil {
		h.gameError(w, r, 0, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/games/%d", game.ID))
	writeJSON(w, http.StatusCreated, game)
}

// createImportedGame adds a game from IGDB. Asking for one that is already in the
// already having the game is not an error: it answers 200 with that game, instead of 201.
func (h *handler) createImportedGame(w http.ResponseWriter, r *http.Request, req createGameRequest) {
	if req.Name != "" || req.CoverURL != nil || req.ReleaseYear != nil ||
		req.TimeToBeatMinutes != nil || req.GenreIDs != nil {
		badRequest(w, "with igdb_id, send no other fields; edit the game after it is added")
		return
	}
	if *req.IGDBID < 1 {
		badRequest(w, "igdb_id must be a positive whole number")
		return
	}

	// Look in the user's own games first: that works even when IGDB does not.
	game, err := h.store.GameByIGDBID(r.Context(), currentUserID, *req.IGDBID)
	status := http.StatusOK
	if errors.Is(err, store.ErrNotFound) {
		imp, fetchErr := h.fetchImport(r.Context(), *req.IGDBID)
		if fetchErr != nil {
			h.igdbError(w, r, fetchErr)
			return
		}
		var created bool
		game, created, err = h.store.ImportGame(r.Context(), currentUserID, imp)
		if created {
			status = http.StatusCreated
		}
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/games/%d", game.ID))
	writeJSON(w, status, game)
}

func (h *handler) updateGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req updateGameRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	game, err := h.store.UpdateGame(r.Context(), currentUserID, id, func(fields *store.GameFields) error {
		if err := req.apply(fields); err != nil {
			return err
		}
		return validateGame(fields)
	})
	if err != nil {
		h.gameError(w, r, id, err)
		return
	}
	writeJSON(w, http.StatusOK, game)
}

func (h *handler) deleteGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteGame(r.Context(), currentUserID, id); err != nil {
		h.gameError(w, r, id, err)
		return
	}
	// 204 means "done, and there is nothing to send back".
	w.WriteHeader(http.StatusNoContent)
}

// apply copies the fields present in the request onto the game's current values.
func (req updateGameRequest) apply(fields *store.GameFields) error {
	if req.Name.Set {
		if req.Name.Value == nil {
			return inputError("name cannot be null")
		}
		fields.Name = *req.Name.Value
	}
	if req.CoverURL.Set {
		fields.CoverURL = req.CoverURL.Value
	}
	if req.ReleaseYear.Set {
		fields.ReleaseYear = req.ReleaseYear.Value
	}
	if req.TimeToBeatMinutes.Set {
		fields.TimeToBeatMinutes = req.TimeToBeatMinutes.Value
		// A value typed in by hand is marked so an IGDB refresh will not replace it.
		fields.TimeToBeatSource = sourceFor(req.TimeToBeatMinutes.Value)
	}
	if req.GenreIDs.Set {
		if req.GenreIDs.Value == nil {
			return inputError("genre_ids cannot be null; use [] to remove all genres")
		}
		fields.GenreIDs = *req.GenreIDs.Value
	}
	return nil
}

// sourceFor gives the time-to-beat source for a value entered by hand.
func sourceFor(minutes *int) *string {
	if minutes == nil {
		return nil
	}
	source := store.SourceManual
	return &source
}

// validateGame checks the values and tidies them: it trims the name and removes
// repeated genre ids.
func validateGame(fields *store.GameFields) error {
	fields.Name = strings.TrimSpace(fields.Name)
	if fields.Name == "" {
		return inputError("name is required")
	}
	if err := checkText("name", fields.Name, maxNameLength); err != nil {
		return err
	}

	if fields.CoverURL != nil {
		// Only web addresses: the UI will use this as an image source.
		parsed, err := url.Parse(*fields.CoverURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return inputError("cover_url must be an http or https URL")
		}
	}

	if y := fields.ReleaseYear; y != nil && (*y < minYear || *y > maxYear) {
		return inputError(fmt.Sprintf("release_year must be between %d and %d", minYear, maxYear))
	}

	if m := fields.TimeToBeatMinutes; m != nil && (*m < 1 || *m > maxTimeToBeatMinutes) {
		return inputError(fmt.Sprintf("time_to_beat_minutes must be between 1 and %d", maxTimeToBeatMinutes))
	}

	slices.Sort(fields.GenreIDs)
	fields.GenreIDs = slices.Compact(fields.GenreIDs)
	return nil
}

// gameError turns an error from the store into the matching response.
func (h *handler) gameError(w http.ResponseWriter, r *http.Request, id int64, err error) {
	var invalid inputError
	switch {
	case errors.As(err, &invalid):
		badRequest(w, invalid.Error())
	case errors.Is(err, store.ErrNotFound):
		notFound(w, fmt.Sprintf("game %d not found", id))
	case errors.Is(err, store.ErrUnknownGenre):
		badRequest(w, "genre_ids contains a genre that does not exist")
	default:
		h.serverError(w, r, err)
	}
}
