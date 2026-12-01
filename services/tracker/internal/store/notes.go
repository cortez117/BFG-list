package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Note is one dated entry in a playthrough's notes log.
type Note struct {
	ID      int64     `json:"id"`
	NotedAt time.Time `json:"noted_at"`
	Body    string    `json:"body"`
}

// NoteFields are the parts of a note that can be written. Callers must validate
// them first.
type NoteFields struct {
	NotedAt time.Time
	Body    string
}

// Each method returns ErrNotFound if the user has no such playthrough, so the
// caller can tell that apart from ErrNoteNotFound.

// ListNotes returns a playthrough's notes, oldest first.
func (s *Store) ListNotes(ctx context.Context, userID, playthroughID int64) ([]Note, error) {
	if err := checkPlaythrough(ctx, s.queries, userID, playthroughID); err != nil {
		return nil, err
	}
	return listNotes(ctx, s.queries, playthroughID)
}

// CreateNote adds an entry to a playthrough's notes log.
func (s *Store) CreateNote(ctx context.Context, userID, playthroughID int64, fields NoteFields) (Note, error) {
	var note Note
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := checkPlaythrough(ctx, q, userID, playthroughID); err != nil {
			return err
		}
		row, err := q.CreateNote(ctx, sqlc.CreateNoteParams{
			PlaythroughID: playthroughID,
			NotedAt:       fields.NotedAt,
			Body:          fields.Body,
		})
		if err != nil {
			return fmt.Errorf("insert note: %w", err)
		}
		note = toNote(row)
		return nil
	})
	return note, err
}

// UpdateNote changes a note. Like UpdateGame, it passes the current values to
// change and saves the result, all in one transaction.
func (s *Store) UpdateNote(ctx context.Context, userID, playthroughID, noteID int64, change func(*NoteFields) error) (Note, error) {
	var note Note
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := checkPlaythrough(ctx, q, userID, playthroughID); err != nil {
			return err
		}
		row, err := q.GetNoteForUpdate(ctx, sqlc.GetNoteForUpdateParams{ID: noteID, PlaythroughID: playthroughID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoteNotFound
		}
		if err != nil {
			return fmt.Errorf("lock note: %w", err)
		}

		fields := NoteFields{NotedAt: row.NotedAt, Body: row.Body}
		if err := change(&fields); err != nil {
			return err
		}

		row, err = q.UpdateNote(ctx, sqlc.UpdateNoteParams{ID: noteID, NotedAt: fields.NotedAt, Body: fields.Body})
		if err != nil {
			return fmt.Errorf("update note: %w", err)
		}
		note = toNote(row)
		return nil
	})
	return note, err
}

// DeleteNote removes one entry from a playthrough's notes log.
func (s *Store) DeleteNote(ctx context.Context, userID, playthroughID, noteID int64) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := checkPlaythrough(ctx, q, userID, playthroughID); err != nil {
			return err
		}
		deleted, err := q.DeleteNote(ctx, sqlc.DeleteNoteParams{ID: noteID, PlaythroughID: playthroughID})
		if err != nil {
			return fmt.Errorf("delete note: %w", err)
		}
		if deleted == 0 {
			return ErrNoteNotFound
		}
		return nil
	})
}

// checkPlaythrough returns ErrNotFound unless the user has this playthrough.
func checkPlaythrough(ctx context.Context, q *sqlc.Queries, userID, id int64) error {
	_, err := q.CheckPlaythrough(ctx, sqlc.CheckPlaythroughParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check playthrough: %w", err)
	}
	return nil
}

// listNotes returns a playthrough's notes, oldest first. The caller must already
// have checked that the playthrough belongs to the user.
func listNotes(ctx context.Context, q *sqlc.Queries, playthroughID int64) ([]Note, error) {
	rows, err := q.ListNotes(ctx, playthroughID)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	notes := make([]Note, 0, len(rows))
	for _, row := range rows {
		notes = append(notes, toNote(row))
	}
	return notes, nil
}

func toNote(row sqlc.PlaythroughNote) Note {
	// UTC, so the API's times do not depend on the server's time zone.
	return Note{ID: row.ID, NotedAt: row.NotedAt.UTC(), Body: row.Body}
}
