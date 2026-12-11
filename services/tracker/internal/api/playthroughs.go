package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// currentUserID is who every request acts as until M5 adds login.
const currentUserID int64 = 1

// Limits on what a playthrough may contain.
const (
	maxRating              = 10
	maxFinalThoughtsLength = 10_000
	maxMinutesPlayed       = 1_000_000
)

var statuses = []string{
	store.StatusBacklog,
	store.StatusPlaying,
	store.StatusCompleted,
	store.StatusDropped,
}

// playthroughRequest is the body of both POST /api/playthroughs and PATCH
// /api/playthroughs/{id}. Every field is optional, except that a new playthrough
// needs a game_id.
type playthroughRequest struct {
	GameID        optional[int64]   `json:"game_id"`
	PlatformID    optional[int64]   `json:"platform_id"`
	Status        optional[string]  `json:"status"`
	StartedOn     optional[string]  `json:"started_on"`
	CompletedOn   optional[string]  `json:"completed_on"`
	Rating        optional[float64] `json:"rating"`
	FinalThoughts optional[string]  `json:"final_thoughts"`
	MinutesPlayed optional[int]     `json:"minutes_played"`
}

// createPlaythroughRequest also allows an igdb_id in place of game_id, to import
// the game and record a playthrough of it in one step.
type createPlaythroughRequest struct {
	playthroughRequest
	IGDBID *int64 `json:"igdb_id"`
}

func (h *handler) listPlaythroughs(w http.ResponseWriter, r *http.Request) {
	query, err := parseListQuery(r.URL.RawQuery)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	list, err := h.store.ListPlaythroughs(r.Context(), currentUserID, query)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *handler) getPlaythrough(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	playthrough, err := h.store.GetPlaythrough(r.Context(), currentUserID, id)
	if err != nil {
		h.playthroughError(w, r, id, err)
		return
	}
	writeJSON(w, http.StatusOK, playthrough)
}

func (h *handler) createPlaythrough(w http.ResponseWriter, r *http.Request) {
	var req createPlaythroughRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	switch {
	case req.IGDBID != nil && req.GameID.Set:
		badRequest(w, "send game_id or igdb_id, not both")
		return
	case req.IGDBID != nil && *req.IGDBID < 1:
		badRequest(w, "igdb_id must be a positive whole number")
		return
	case req.IGDBID == nil && !req.GameID.Set:
		badRequest(w, "game_id or igdb_id is required")
		return
	}

	// Start from the defaults, then apply whatever the client sent.
	fields := store.PlaythroughFields{Status: store.StatusBacklog}
	if err := req.apply(&fields); err != nil {
		badRequest(w, err.Error())
		return
	}

	// The request is known to be good before IGDB is asked for anything.
	var imp *store.Import
	if req.IGDBID != nil {
		game, err := h.store.GameByIGDBID(r.Context(), currentUserID, *req.IGDBID)
		switch {
		case err == nil:
			fields.GameID = game.ID
		case errors.Is(err, store.ErrNotFound):
			fetched, err := h.fetchImport(r.Context(), *req.IGDBID)
			if err != nil {
				h.igdbError(w, r, err)
				return
			}
			imp = &fetched
		default:
			h.serverError(w, r, err)
			return
		}
	}

	playthrough, err := h.store.CreatePlaythrough(r.Context(), currentUserID, fields, imp)
	if err != nil {
		h.playthroughError(w, r, 0, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/playthroughs/%d", playthrough.ID))
	writeJSON(w, http.StatusCreated, playthrough)
}

func (h *handler) updatePlaythrough(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req playthroughRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// req.apply is a method value: it already carries req with it.
	playthrough, err := h.store.UpdatePlaythrough(r.Context(), currentUserID, id, req.apply)
	if err != nil {
		h.playthroughError(w, r, id, err)
		return
	}
	writeJSON(w, http.StatusOK, playthrough)
}

func (h *handler) deletePlaythrough(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.store.DeletePlaythrough(r.Context(), currentUserID, id); err != nil {
		h.playthroughError(w, r, id, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// apply copies the fields present in the request onto fields, then checks that the
// result as a whole is valid. Checking the result matters: a request that only
// sends completed_on still has to agree with the stored started_on.
func (req playthroughRequest) apply(fields *store.PlaythroughFields) error {
	if req.GameID.Set {
		if req.GameID.Value == nil {
			return inputError("game_id cannot be null")
		}
		if *req.GameID.Value < 1 {
			return inputError("game_id must be a positive whole number")
		}
		fields.GameID = *req.GameID.Value
	}
	if req.PlatformID.Set {
		fields.PlatformID = req.PlatformID.Value
	}
	if req.Status.Set {
		if req.Status.Value == nil {
			return inputError("status cannot be null")
		}
		fields.Status = *req.Status.Value
	}
	if req.StartedOn.Set {
		date, err := parseDate("started_on", req.StartedOn.Value)
		if err != nil {
			return err
		}
		fields.StartedOn = date
	}
	if req.CompletedOn.Set {
		date, err := parseDate("completed_on", req.CompletedOn.Value)
		if err != nil {
			return err
		}
		fields.CompletedOn = date
	}
	if req.Rating.Set {
		fields.Rating = req.Rating.Value
	}
	if req.FinalThoughts.Set {
		fields.FinalThoughts = req.FinalThoughts.Value
	}
	if req.MinutesPlayed.Set {
		fields.MinutesPlayed = req.MinutesPlayed.Value
	}
	return validatePlaythrough(fields)
}

// parseDate reads a date from a request. A null date stays nil.
func parseDate(field string, value *string) (*store.Date, error) {
	if value == nil {
		return nil, nil
	}
	date, err := store.ParseDate(*value)
	if err != nil {
		return nil, inputError(field + ` must be a real date written like "2026-09-01"`)
	}
	return &date, nil
}

// validatePlaythrough checks the values and tidies them: it trims the final
// thoughts, and treats blank text as none.
func validatePlaythrough(fields *store.PlaythroughFields) error {
	if !slices.Contains(statuses, fields.Status) {
		return inputError("status must be one of " + strings.Join(statuses, ", "))
	}

	for _, d := range []struct {
		field string
		date  *store.Date
	}{{"started_on", fields.StartedOn}, {"completed_on", fields.CompletedOn}} {
		if d.date != nil && (d.date.Year() < minYear || d.date.Year() > maxYear) {
			return inputError(fmt.Sprintf("%s must be between the years %d and %d", d.field, minYear, maxYear))
		}
	}
	if fields.StartedOn != nil && fields.CompletedOn != nil && fields.CompletedOn.Before(fields.StartedOn.Time) {
		return inputError("completed_on cannot be before started_on")
	}

	if r := fields.Rating; r != nil {
		if *r < 0 || *r > maxRating {
			return inputError(fmt.Sprintf("rating must be between 0 and %d", maxRating))
		}
		// Floating-point numbers are not exact, so allow a tiny difference.
		if tenths := *r * 10; math.Abs(tenths-math.Round(tenths)) > 1e-9 {
			return inputError("rating can have at most one decimal place")
		}
	}

	if m := fields.MinutesPlayed; m != nil && (*m < 1 || *m > maxMinutesPlayed) {
		return inputError(fmt.Sprintf("minutes_played must be between 1 and %d", maxMinutesPlayed))
	}

	if fields.FinalThoughts != nil {
		text := strings.TrimSpace(*fields.FinalThoughts)
		if err := checkText("final_thoughts", text, maxFinalThoughtsLength); err != nil {
			return err
		}
		fields.FinalThoughts = &text
		if text == "" {
			fields.FinalThoughts = nil
		}
	}
	return nil
}

// playthroughError turns an error from the store into the matching response.
func (h *handler) playthroughError(w http.ResponseWriter, r *http.Request, id int64, err error) {
	var invalid inputError
	switch {
	case errors.As(err, &invalid):
		badRequest(w, invalid.Error())
	case errors.Is(err, store.ErrNotFound):
		notFound(w, fmt.Sprintf("playthrough %d not found", id))
	case errors.Is(err, store.ErrUnknownGame):
		badRequest(w, "game_id is not one of your games")
	case errors.Is(err, store.ErrUnknownPlatform):
		badRequest(w, "platform_id is not a platform that exists")
	default:
		h.serverError(w, r, err)
	}
}
