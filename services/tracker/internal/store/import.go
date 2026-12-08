package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cortez117/BFG-list/services/tracker/internal/store/sqlc"
)

// Import is a game from IGDB that is to be added to the catalog. Its genres come
// as names, so Fields.GenreIDs is ignored.
type Import struct {
	IGDBID     int64
	Fields     GameFields
	GenreNames []string
}

// GameByIGDBID returns the catalog's copy of an IGDB game, or ErrNotFound.
func (s *Store) GameByIGDBID(ctx context.Context, igdbID int64) (Game, error) {
	row, err := s.queries.GetGameByIGDBID(ctx, &igdbID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Game{}, ErrNotFound
	}
	if err != nil {
		return Game{}, fmt.Errorf("get game by IGDB id: %w", err)
	}
	games, err := withGenres(ctx, s.queries, []sqlc.Game{row})
	if err != nil {
		return Game{}, err
	}
	return games[0], nil
}

// GameIDsByIGDBID says which of these IGDB games are in the catalog already. The
// result maps each one's IGDB id to its id here.
func (s *Store) GameIDsByIGDBID(ctx context.Context, igdbIDs []int64) (map[int64]int64, error) {
	rows, err := s.queries.ListGamesByIGDBIDs(ctx, igdbIDs)
	if err != nil {
		return nil, fmt.Errorf("list games by IGDB id: %w", err)
	}
	ids := make(map[int64]int64, len(rows))
	for _, row := range rows {
		ids[*row.IgdbID] = row.ID
	}
	return ids, nil
}

// ImportGame adds an IGDB game to the catalog. If it is there already, that copy
// is returned unchanged and created is false.
func (s *Store) ImportGame(ctx context.Context, imp Import) (game Game, created bool, err error) {
	err = s.inTx(ctx, func(q *sqlc.Queries) error {
		var id int64
		id, created, err = importGame(ctx, q, imp)
		if err != nil {
			return err
		}
		game, err = getGame(ctx, q, id)
		return err
	})
	return game, created, err
}

// importGame does the work of ImportGame inside a transaction.
func importGame(ctx context.Context, q *sqlc.Queries, imp Import) (id int64, created bool, err error) {
	// ON CONFLICT DO NOTHING returns no row if the game is already there, even if
	// another request added it a moment ago.
	id, err = q.CreateImportedGame(ctx, sqlc.CreateImportedGameParams{
		IgdbID:            &imp.IGDBID,
		Name:              imp.Fields.Name,
		CoverUrl:          imp.Fields.CoverURL,
		ReleaseYear:       convert[int16](imp.Fields.ReleaseYear),
		TimeToBeatMinutes: convert[int32](imp.Fields.TimeToBeatMinutes),
		TimeToBeatSource:  imp.Fields.TimeToBeatSource,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		row, err := q.GetGameByIGDBID(ctx, &imp.IGDBID)
		if err != nil {
			return 0, false, fmt.Errorf("get imported game: %w", err)
		}
		return row.ID, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("insert imported game: %w", err)
	}

	// Add any genre that is new to us, then link the game to all of them by name.
	if err := q.AddGenres(ctx, imp.GenreNames); err != nil {
		return 0, false, fmt.Errorf("add new genres: %w", err)
	}
	if err := q.AddGameGenresByName(ctx, sqlc.AddGameGenresByNameParams{GameID: id, Names: imp.GenreNames}); err != nil {
		return 0, false, fmt.Errorf("link genres: %w", err)
	}
	return id, true, nil
}
