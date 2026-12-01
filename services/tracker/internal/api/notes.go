package api

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const maxNoteLength = 10_000

// noteRequest is the body of both POST and PATCH for notes. A new note needs a
// body; noted_at is optional.
type noteRequest struct {
	Body    optional[string] `json:"body"`
	NotedAt optional[string] `json:"noted_at"`
}

func (h *handler) listNotes(w http.ResponseWriter, r *http.Request) {
	playthroughID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	newestFirst, err := parseNotesQuery(r.URL.RawQuery)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	notes, err := h.store.ListNotes(r.Context(), currentUserID, playthroughID)
	if err != nil {
		h.noteError(w, r, playthroughID, 0, err)
		return
	}
	if newestFirst {
		slices.Reverse(notes)
	}
	writeJSON(w, http.StatusOK, notes)
}

func (h *handler) createNote(w http.ResponseWriter, r *http.Request) {
	playthroughID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req noteRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// Start from the default date, then apply whatever the client sent.
	fields := store.NoteFields{NotedAt: time.Now()}
	if err := req.apply(&fields); err != nil {
		badRequest(w, err.Error())
		return
	}

	note, err := h.store.CreateNote(r.Context(), currentUserID, playthroughID, fields)
	if err != nil {
		h.noteError(w, r, playthroughID, 0, err)
		return
	}
	// No Location header: a single note has no GET endpoint to point at.
	writeJSON(w, http.StatusCreated, note)
}

func (h *handler) updateNote(w http.ResponseWriter, r *http.Request) {
	playthroughID, noteID, ok := notePathIDs(w, r)
	if !ok {
		return
	}
	var req noteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	note, err := h.store.UpdateNote(r.Context(), currentUserID, playthroughID, noteID, req.apply)
	if err != nil {
		h.noteError(w, r, playthroughID, noteID, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (h *handler) deleteNote(w http.ResponseWriter, r *http.Request) {
	playthroughID, noteID, ok := notePathIDs(w, r)
	if !ok {
		return
	}
	if err := h.store.DeleteNote(r.Context(), currentUserID, playthroughID, noteID); err != nil {
		h.noteError(w, r, playthroughID, noteID, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// notePathIDs reads both ids from /api/playthroughs/{id}/notes/{noteId}.
func notePathIDs(w http.ResponseWriter, r *http.Request) (playthroughID, noteID int64, ok bool) {
	if playthroughID, ok = pathID(w, r, "id"); !ok {
		return 0, 0, false
	}
	if noteID, ok = pathID(w, r, "noteId"); !ok {
		return 0, 0, false
	}
	return playthroughID, noteID, true
}

// apply copies the fields present in the request onto fields, then checks the
// result and trims the text.
func (req noteRequest) apply(fields *store.NoteFields) error {
	if req.Body.Set {
		if req.Body.Value == nil {
			return inputError("body cannot be null")
		}
		fields.Body = *req.Body.Value
	}
	if req.NotedAt.Set {
		if req.NotedAt.Value == nil {
			return inputError("noted_at cannot be null")
		}
		// RFC 3339 is a date and time with a time zone, so the moment is exact.
		notedAt, err := time.Parse(time.RFC3339, *req.NotedAt.Value)
		if err != nil {
			return inputError(`noted_at must be a date and time with a time zone, like "2026-11-20T21:00:00Z"`)
		}
		fields.NotedAt = notedAt
	}

	fields.Body = strings.TrimSpace(fields.Body)
	if fields.Body == "" {
		return inputError("body is required")
	}
	if err := checkText("body", fields.Body, maxNoteLength); err != nil {
		return err
	}
	if year := fields.NotedAt.UTC().Year(); year < minYear || year > maxYear {
		return inputError(fmt.Sprintf("noted_at must be between the years %d and %d", minYear, maxYear))
	}
	return nil
}

// noteError turns an error from the store into the matching response.
func (h *handler) noteError(w http.ResponseWriter, r *http.Request, playthroughID, noteID int64, err error) {
	var invalid inputError
	switch {
	case errors.As(err, &invalid):
		badRequest(w, invalid.Error())
	case errors.Is(err, store.ErrNotFound):
		notFound(w, fmt.Sprintf("playthrough %d not found", playthroughID))
	case errors.Is(err, store.ErrNoteNotFound):
		notFound(w, fmt.Sprintf("note %d not found on playthrough %d", noteID, playthroughID))
	default:
		h.serverError(w, r, err)
	}
}
