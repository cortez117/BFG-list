package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Values of Playthrough.Status.
const (
	StatusBacklog   = "backlog"
	StatusPlaying   = "playing"
	StatusCompleted = "completed"
	StatusDropped   = "dropped"
)

// Playthrough is one run through a game, with the game included.
type Playthrough struct {
	ID            int64     `json:"id"`
	Status        string    `json:"status"`
	Platform      *Platform `json:"platform"`
	StartedOn     *Date     `json:"started_on"`
	CompletedOn   *Date     `json:"completed_on"`
	Rating        *float64  `json:"rating"`
	FinalThoughts *string   `json:"final_thoughts"`
	// MinutesPlayed is what the player wrote down. EstimatedMinutesPlayed is
	// filled in only when they did not; see estimateMinutes.
	MinutesPlayed          *int `json:"minutes_played"`
	EstimatedMinutesPlayed *int `json:"estimated_minutes_played"`
	Game                   Game `json:"game"`
}

// estimateMinutes guesses the time played when none was recorded: a completed
// playthrough is taken to have lasted the game's time to beat. For any other
// status the full time would overstate it, so there is no guess.
func estimateMinutes(status string, recorded, timeToBeat *int) *int {
	if recorded != nil || status != StatusCompleted {
		return nil
	}
	return timeToBeat
}

// PlaythroughSummary is a playthrough as it appears in a list. Embedding
// Playthrough puts its fields at the same level in the JSON.
type PlaythroughSummary struct {
	Playthrough
	NotesCount int64 `json:"notes_count"`
}

// PlaythroughDetail is a single playthrough with its whole notes log.
type PlaythroughDetail struct {
	Playthrough
	Notes []Note `json:"notes"`
}

// PlaythroughFields are the parts of a playthrough that can be changed. Callers
// must validate them first.
type PlaythroughFields struct {
	GameID        int64
	PlatformID    *int64
	Status        string
	StartedOn     *Date
	CompletedOn   *Date
	Rating        *float64
	FinalThoughts *string
	MinutesPlayed *int
}

// Values of PlaythroughQuery.SortBy. The list query knows these names.
const (
	SortAdded       = "added" // the order the playthroughs were recorded in
	SortRating      = "rating"
	SortTimeToBeat  = "time_to_beat"
	SortStartedOn   = "started_on"
	SortCompletedOn = "completed_on"
	SortName        = "name"
	SortPlatform    = "platform"
	SortGenre       = "genre"
)

// PlaythroughQuery says which playthroughs to list and in what order. An empty
// slice or a nil year means "do not filter on this".
type PlaythroughQuery struct {
	Statuses      []string
	PlatformIDs   []int64
	GenreIDs      []int64
	StartedYear   *int
	CompletedYear *int
	SortBy        string
	Descending    bool
}

// ListPlaythroughs returns the user's playthroughs that match the query.
// Playthroughs with no value to sort by come last in either direction.
func (s *Store) ListPlaythroughs(ctx context.Context, userID int64, query PlaythroughQuery) ([]PlaythroughSummary, error) {
	rows, err := s.queries.ListPlaythroughs(ctx, sqlc.ListPlaythroughsParams{
		UserID:        userID,
		Statuses:      query.Statuses,
		PlatformIds:   query.PlatformIDs,
		GenreIds:      query.GenreIDs,
		StartedYear:   convert[int32](query.StartedYear),
		CompletedYear: convert[int32](query.CompletedYear),
		SortBy:        query.SortBy,
		Descending:    query.Descending,
	})
	if err != nil {
		return nil, fmt.Errorf("list playthroughs: %w", err)
	}

	gameRows := make([]sqlc.Game, 0, len(rows))
	for _, row := range rows {
		gameRows = append(gameRows, row.Game)
	}
	// One Game comes back per row, in the same order.
	games, err := withGenres(ctx, s.queries, gameRows)
	if err != nil {
		return nil, err
	}

	list := make([]PlaythroughSummary, 0, len(rows))
	for i, row := range rows {
		list = append(list, PlaythroughSummary{
			Playthrough: toPlaythrough(row.Playthrough, row.PlatformName, games[i]),
			NotesCount:  row.NotesCount,
		})
	}
	return list, nil
}

// GetPlaythrough returns one of a user's playthroughs, or ErrNotFound.
func (s *Store) GetPlaythrough(ctx context.Context, userID, id int64) (PlaythroughDetail, error) {
	return getPlaythrough(ctx, s.queries, userID, id)
}

// CreatePlaythrough records a new playthrough of a game for a user. If imp is not
// nil, that game is imported first and used instead of fields.GameID. Both happen
// together or not at all.
func (s *Store) CreatePlaythrough(ctx context.Context, userID int64, fields PlaythroughFields, imp *Import) (PlaythroughDetail, error) {
	var created PlaythroughDetail
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if imp != nil {
			gameID, _, err := importGame(ctx, q, userID, *imp)
			if err != nil {
				return err
			}
			fields.GameID = gameID
		}
		id, err := q.CreatePlaythrough(ctx, sqlc.CreatePlaythroughParams{
			UserID:        userID,
			GameID:        fields.GameID,
			PlatformID:    fields.PlatformID,
			Status:        fields.Status,
			StartedOn:     fromDate(fields.StartedOn),
			CompletedOn:   fromDate(fields.CompletedOn),
			Rating:        fields.Rating,
			FinalThoughts: fields.FinalThoughts,
			MinutesPlayed: convert[int32](fields.MinutesPlayed),
		})
		if err != nil {
			return playthroughWriteError("insert playthrough", err)
		}
		created, err = getPlaythrough(ctx, q, userID, id)
		return err
	})
	return created, err
}

// UpdatePlaythrough changes a playthrough. Like UpdateGame, it passes the current
// values to change and saves the result, all in one transaction.
func (s *Store) UpdatePlaythrough(ctx context.Context, userID, id int64, change func(*PlaythroughFields) error) (PlaythroughDetail, error) {
	var updated PlaythroughDetail
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetPlaythroughForUpdate(ctx, sqlc.GetPlaythroughForUpdateParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock playthrough: %w", err)
		}

		fields := PlaythroughFields{
			GameID:        row.GameID,
			PlatformID:    row.PlatformID,
			Status:        row.Status,
			StartedOn:     toDate(row.StartedOn),
			CompletedOn:   toDate(row.CompletedOn),
			Rating:        row.Rating,
			FinalThoughts: row.FinalThoughts,
			MinutesPlayed: convert[int](row.MinutesPlayed),
		}
		if err := change(&fields); err != nil {
			return err
		}

		if err := q.UpdatePlaythrough(ctx, sqlc.UpdatePlaythroughParams{
			ID:            id,
			GameID:        fields.GameID,
			PlatformID:    fields.PlatformID,
			Status:        fields.Status,
			StartedOn:     fromDate(fields.StartedOn),
			CompletedOn:   fromDate(fields.CompletedOn),
			Rating:        fields.Rating,
			FinalThoughts: fields.FinalThoughts,
			MinutesPlayed: convert[int32](fields.MinutesPlayed),
		}); err != nil {
			return playthroughWriteError("update playthrough", err)
		}
		updated, err = getPlaythrough(ctx, q, userID, id)
		return err
	})
	return updated, err
}

// DeletePlaythrough removes a playthrough and its notes. It returns ErrNotFound
// if the user has no such playthrough.
func (s *Store) DeletePlaythrough(ctx context.Context, userID, id int64) error {
	deleted, err := s.queries.DeletePlaythrough(ctx, sqlc.DeletePlaythroughParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete playthrough: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

func getPlaythrough(ctx context.Context, q *sqlc.Queries, userID, id int64) (PlaythroughDetail, error) {
	row, err := q.GetPlaythrough(ctx, sqlc.GetPlaythroughParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return PlaythroughDetail{}, ErrNotFound
	}
	if err != nil {
		return PlaythroughDetail{}, fmt.Errorf("get playthrough: %w", err)
	}
	games, err := withGenres(ctx, q, []sqlc.Game{row.Game})
	if err != nil {
		return PlaythroughDetail{}, err
	}
	notes, err := listNotes(ctx, q, id)
	if err != nil {
		return PlaythroughDetail{}, err
	}
	return PlaythroughDetail{
		Playthrough: toPlaythrough(row.Playthrough, row.PlatformName, games[0]),
		Notes:       notes,
	}, nil
}

// toPlaythrough combines a database row with its platform name and game.
func toPlaythrough(row sqlc.Playthrough, platformName *string, game Game) Playthrough {
	var platform *Platform
	if row.PlatformID != nil && platformName != nil {
		platform = &Platform{ID: *row.PlatformID, Name: *platformName}
	}
	minutes := convert[int](row.MinutesPlayed)
	return Playthrough{
		MinutesPlayed:          minutes,
		EstimatedMinutesPlayed: estimateMinutes(row.Status, minutes, game.TimeToBeatMinutes),

		ID:            row.ID,
		Status:        row.Status,
		Platform:      platform,
		StartedOn:     toDate(row.StartedOn),
		CompletedOn:   toDate(row.CompletedOn),
		Rating:        row.Rating,
		FinalThoughts: row.FinalThoughts,
		Game:          game,
	}
}

// playthroughWriteError recognises a game or platform id that does not exist. The
// constraint name says which foreign key was violated.
func playthroughWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.ConstraintName {
		case "playthroughs_game_id_fkey":
			return ErrUnknownGame
		case "playthroughs_platform_id_fkey":
			return ErrUnknownPlatform
		}
	}
	return fmt.Errorf("%s: %w", action, err)
}
