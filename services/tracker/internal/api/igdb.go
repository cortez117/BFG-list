package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/cortez117/BFG-list/services/tracker/internal/igdbservice"
	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const maxSearchLength = 100

// IGDB is what the tracker needs from igdb-service. *igdbservice.Client provides
// it; tests use a fake.
type IGDB interface {
	Search(ctx context.Context, text string) ([]igdbservice.SearchResult, error)
	Game(ctx context.Context, igdbID int64) (igdbservice.Game, error)
}

// searchResult is an IGDB match, marked with our id if the user already has it.
type searchResult struct {
	igdbservice.SearchResult
	GameID *int64 `json:"game_id"`
}

func (h *handler) searchGames(w http.ResponseWriter, r *http.Request) {
	values, err := parseValues(r.URL.RawQuery, "q")
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	text, _, err := single(values, "q")
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxSearchLength {
		badRequest(w, "q must be 1 to 100 characters")
		return
	}

	found, err := h.igdb.Search(r.Context(), text)
	if err != nil {
		h.igdbError(w, r, err)
		return
	}
	igdbIDs := make([]int64, 0, len(found))
	for _, f := range found {
		igdbIDs = append(igdbIDs, f.IGDBID)
	}
	ours, err := h.store.GameIDsByIGDBID(r.Context(), currentUserID, igdbIDs)
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	results := make([]searchResult, 0, len(found))
	for _, f := range found {
		result := searchResult{SearchResult: f}
		if id, ok := ours[f.IGDBID]; ok {
			result.GameID = &id
		}
		results = append(results, result)
	}
	writeJSON(w, http.StatusOK, results)
}

// fetchImport asks IGDB for a game and prepares it to be added.
func (h *handler) fetchImport(ctx context.Context, igdbID int64) (store.Import, error) {
	game, err := h.igdb.Game(ctx, igdbID)
	if err != nil {
		return store.Import{}, err
	}

	fields := store.GameFields{
		Name:              shorten(strings.TrimSpace(game.Name), maxNameLength),
		CoverURL:          game.CoverURL,
		ReleaseYear:       game.ReleaseYear,
		TimeToBeatMinutes: game.TimeToBeatMinutes,
	}
	// Leave out a value we cannot store rather than refuse the whole game.
	if y := fields.ReleaseYear; y != nil && (*y < minYear || *y > maxYear) {
		fields.ReleaseYear = nil
	}
	if m := fields.TimeToBeatMinutes; m != nil && (*m < 1 || *m > maxTimeToBeatMinutes) {
		fields.TimeToBeatMinutes = nil
	}
	if fields.TimeToBeatMinutes != nil {
		source := store.SourceIGDB
		fields.TimeToBeatSource = &source
	}
	if err := validateGame(&fields); err != nil {
		// Not the client's mistake, so do not pass it on as one.
		return store.Import{}, errors.New("IGDB game cannot be stored: " + err.Error())
	}
	return store.Import{IGDBID: igdbID, Fields: fields, GenreNames: game.Genres}, nil
}

// shorten cuts text to at most max characters.
func shorten(text string, max int) string {
	if runes := []rune(text); len(runes) > max {
		return strings.TrimSpace(string(runes[:max]))
	}
	return text
}

// igdbError answers when IGDB could not give us what we asked for.
func (h *handler) igdbError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, igdbservice.ErrNotFound) {
		badRequest(w, "igdb_id is not a game on IGDB")
		return
	}
	h.logger.Error("IGDB lookup failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusBadGateway, "upstream_error",
		"IGDB is not available right now; you can still add games by hand")
}
