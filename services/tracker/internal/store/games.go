package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Values of Game.TimeToBeatSource.
const (
	SourceIGDB   = "igdb"
	SourceManual = "manual"
)

// Game is a game in a user's collection. A nil pointer field means "unknown" and
// appears as null in JSON.
type Game struct {
	ID                int64   `json:"id"`
	IGDBID            *int64  `json:"igdb_id"`
	Name              string  `json:"name"`
	CoverURL          *string `json:"cover_url"`
	ReleaseYear       *int    `json:"release_year"`
	Genres            []Genre `json:"genres"`
	TimeToBeatMinutes *int    `json:"time_to_beat_minutes"`
	TimeToBeatSource  *string `json:"time_to_beat_source"`
}

// GameFields are the parts of a game that can be written. Callers must validate
// them first: ReleaseYear and TimeToBeatMinutes have to fit their columns.
type GameFields struct {
	Name              string
	CoverURL          *string
	ReleaseYear       *int
	TimeToBeatMinutes *int
	TimeToBeatSource  *string
	GenreIDs          []int64
}

// ListGames returns the user's games, by name.
func (s *Store) ListGames(ctx context.Context, userID int64) ([]Game, error) {
	rows, err := s.queries.ListGames(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	return withGenres(ctx, s.queries, rows)
}

// GetGame returns one of the user's games, or ErrNotFound. Another user's game
// is not found either.
func (s *Store) GetGame(ctx context.Context, userID, id int64) (Game, error) {
	return getGame(ctx, s.queries, userID, id)
}

// CreateGame adds a game and its genres to the user's games.
func (s *Store) CreateGame(ctx context.Context, userID int64, fields GameFields) (Game, error) {
	var game Game
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		row, err := q.CreateGame(ctx, sqlc.CreateGameParams{
			UserID:            userID,
			Name:              fields.Name,
			CoverUrl:          fields.CoverURL,
			ReleaseYear:       convert[int16](fields.ReleaseYear),
			TimeToBeatMinutes: convert[int32](fields.TimeToBeatMinutes),
			TimeToBeatSource:  fields.TimeToBeatSource,
		})
		if err != nil {
			return fmt.Errorf("insert game: %w", err)
		}
		if err := setGenres(ctx, q, row.ID, fields.GenreIDs); err != nil {
			return err
		}
		game, err = getGame(ctx, q, userID, row.ID)
		return err
	})
	return game, err
}

// UpdateGame changes a game. It passes the current values to change, which edits
// them in place; the result is then saved. If change returns an error, nothing is
// saved and that error is returned. All of this happens in one transaction.
func (s *Store) UpdateGame(ctx context.Context, userID, id int64, change func(*GameFields) error) (Game, error) {
	var game Game
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetGameForUpdate(ctx, sqlc.GetGameForUpdateParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock game: %w", err)
		}
		current, err := withGenres(ctx, q, []sqlc.Game{row})
		if err != nil {
			return err
		}

		fields := GameFields{
			Name:              row.Name,
			CoverURL:          row.CoverUrl,
			ReleaseYear:       current[0].ReleaseYear,
			TimeToBeatMinutes: current[0].TimeToBeatMinutes,
			TimeToBeatSource:  row.TimeToBeatSource,
		}
		for _, genre := range current[0].Genres {
			fields.GenreIDs = append(fields.GenreIDs, genre.ID)
		}

		if err := change(&fields); err != nil {
			return err
		}

		if _, err := q.UpdateGame(ctx, sqlc.UpdateGameParams{
			ID:                id,
			UserID:            userID,
			Name:              fields.Name,
			CoverUrl:          fields.CoverURL,
			ReleaseYear:       convert[int16](fields.ReleaseYear),
			TimeToBeatMinutes: convert[int32](fields.TimeToBeatMinutes),
			TimeToBeatSource:  fields.TimeToBeatSource,
		}); err != nil {
			return fmt.Errorf("update game: %w", err)
		}
		if err := q.DeleteGameGenres(ctx, id); err != nil {
			return fmt.Errorf("clear genres: %w", err)
		}
		if err := setGenres(ctx, q, id, fields.GenreIDs); err != nil {
			return err
		}
		game, err = getGame(ctx, q, userID, id)
		return err
	})
	return game, err
}

// DeleteGame removes one of the user's games along with its playthroughs and their notes. It
// returns ErrNotFound if there is no such game.
func (s *Store) DeleteGame(ctx context.Context, userID, id int64) error {
	deleted, err := s.queries.DeleteGame(ctx, sqlc.DeleteGameParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete game: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

func getGame(ctx context.Context, q *sqlc.Queries, userID, id int64) (Game, error) {
	row, err := q.GetGame(ctx, sqlc.GetGameParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Game{}, ErrNotFound
	}
	if err != nil {
		return Game{}, fmt.Errorf("get game: %w", err)
	}
	games, err := withGenres(ctx, q, []sqlc.Game{row})
	if err != nil {
		return Game{}, err
	}
	return games[0], nil
}

// withGenres converts database rows to Games and fills in their genres.
func withGenres(ctx context.Context, q *sqlc.Queries, rows []sqlc.Game) ([]Game, error) {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	links, err := q.ListGenresForGames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list game genres: %w", err)
	}
	byGame := make(map[int64][]Genre)
	for _, link := range links {
		byGame[link.GameID] = append(byGame[link.GameID], Genre{ID: link.ID, Name: link.Name})
	}

	games := make([]Game, 0, len(rows))
	for _, row := range rows {
		genres := byGame[row.ID]
		if genres == nil {
			genres = []Genre{}
		}
		games = append(games, Game{
			ID:                row.ID,
			IGDBID:            row.IgdbID,
			Name:              row.Name,
			CoverURL:          row.CoverUrl,
			ReleaseYear:       convert[int](row.ReleaseYear),
			Genres:            genres,
			TimeToBeatMinutes: convert[int](row.TimeToBeatMinutes),
			TimeToBeatSource:  row.TimeToBeatSource,
		})
	}
	return games, nil
}

// setGenres links a game to genres. The game must not already have any of them.
func setGenres(ctx context.Context, q *sqlc.Queries, gameID int64, genreIDs []int64) error {
	err := q.AddGameGenres(ctx, sqlc.AddGameGenresParams{GameID: gameID, GenreIds: genreIDs})

	// 23503 is Postgres' "foreign key violation": a genre id that does not exist.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrUnknownGenre
	}
	if err != nil {
		return fmt.Errorf("add genres: %w", err)
	}
	return nil
}

// convert changes the integer type behind a pointer, keeping nil as nil.
// It is a generic function: To and From are filled in by the compiler.
func convert[To, From ~int | ~int16 | ~int32](value *From) *To {
	if value == nil {
		return nil
	}
	converted := To(*value)
	return &converted
}
