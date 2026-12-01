package store

import (
	"context"
	"fmt"
)

// Genre is a game genre. The struct tags set the field names used in JSON.
type Genre struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Platform is something a game can be played on.
type Platform struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ListGenres returns every genre, by name.
func (s *Store) ListGenres(ctx context.Context) ([]Genre, error) {
	rows, err := s.queries.ListGenres(ctx)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}

	// make (rather than a nil slice) so that "no rows" encodes as [] and not null.
	genres := make([]Genre, 0, len(rows))
	for _, row := range rows {
		// Allowed because both types have identical fields; tags are ignored.
		genres = append(genres, Genre(row))
	}
	return genres, nil
}

// ListPlatforms returns every platform, by name.
func (s *Store) ListPlatforms(ctx context.Context) ([]Platform, error) {
	rows, err := s.queries.ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}

	platforms := make([]Platform, 0, len(rows))
	for _, row := range rows {
		platforms = append(platforms, Platform(row))
	}
	return platforms, nil
}
