package store

import (
	"context"
	"fmt"
	"time"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Note is one dated entry in a playthrough's notes log.
type Note struct {
	ID      int64     `json:"id"`
	NotedAt time.Time `json:"noted_at"`
	Body    string    `json:"body"`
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
		// UTC, so the API's times do not depend on the server's time zone.
		notes = append(notes, Note{ID: row.ID, NotedAt: row.NotedAt.UTC(), Body: row.Body})
	}
	return notes, nil
}
