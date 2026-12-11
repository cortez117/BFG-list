package store

import (
	"cmp"
	"context"
	"maps"
	"math"
	"slices"
)

// Stats sums up all of a user's playthroughs.
type Stats struct {
	Completed  CompletedStats  `json:"completed"`
	Ratings    RatingStats     `json:"ratings"`
	TimePlayed TimePlayedStats `json:"time_played"`
}

// CompletedStats counts completed playthroughs, so a game finished twice counts
// twice. Undated ones have no completion date to give them a year.
type CompletedStats struct {
	Total   int         `json:"total"`
	ByYear  []YearCount `json:"by_year"` // oldest first, years with none left out
	Undated int         `json:"undated"`
}

// YearCount is how many playthroughs were completed in one year.
type YearCount struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

// RatingStats covers every playthrough that has a rating, whatever its status.
type RatingStats struct {
	Average *float64 `json:"average"` // null when nothing is rated
	Count   int      `json:"count"`
}

// PlayTime is a length of time, and how much of it is estimated rather than
// recorded.
type PlayTime struct {
	Minutes          int `json:"minutes"`
	EstimatedMinutes int `json:"estimated_minutes"`
}

func (t *PlayTime) add(p Playthrough) {
	if p.MinutesPlayed != nil {
		t.Minutes += *p.MinutesPlayed
	}
	if p.EstimatedMinutesPlayed != nil {
		t.Minutes += *p.EstimatedMinutesPlayed
		t.EstimatedMinutes += *p.EstimatedMinutesPlayed
	}
}

// TimePlayedStats is the time spent playing, in all and by genre.
type TimePlayedStats struct {
	Total PlayTime `json:"total"`
	// Completed playthroughs that could not be counted, having neither a recorded
	// time nor a time to beat to estimate from.
	UncountedCompleted int `json:"uncounted_completed"`
	// Most time first. A game with several genres counts in each, so these can
	// add up to more than the total.
	ByGenre []GenreTime `json:"by_genre"`
}

// GenreTime is the time spent on one genre. A nil Genre stands for games that
// have none.
type GenreTime struct {
	Genre *Genre `json:"genre"`
	PlayTime
}

// Stats returns the figures for all of a user's playthroughs.
func (s *Store) Stats(ctx context.Context, userID int64) (Stats, error) {
	// Working from the full list, rather than adding up in SQL, keeps one rule
	// for estimating time. A personal library is small enough for that.
	list, err := s.ListPlaythroughs(ctx, userID, PlaythroughQuery{SortBy: SortAdded})
	if err != nil {
		return Stats{}, err
	}
	playthroughs := make([]Playthrough, 0, len(list))
	for _, item := range list {
		playthroughs = append(playthroughs, item.Playthrough)
	}
	return summarise(playthroughs), nil
}

// summarise does the adding up. It needs no database, so it is easy to test.
func summarise(playthroughs []Playthrough) Stats {
	var stats Stats
	years := map[int]int{}
	genres := map[Genre]*PlayTime{}
	var noGenre PlayTime
	var ratingTotal float64

	for _, p := range playthroughs {
		if p.Status == StatusCompleted {
			stats.Completed.Total++
			if p.CompletedOn == nil {
				stats.Completed.Undated++
			} else {
				years[p.CompletedOn.Year()]++
			}
		}

		if p.Rating != nil {
			stats.Ratings.Count++
			ratingTotal += *p.Rating
		}

		if p.MinutesPlayed == nil && p.EstimatedMinutesPlayed == nil {
			if p.Status == StatusCompleted {
				stats.TimePlayed.UncountedCompleted++
			}
			continue // no time to add
		}
		stats.TimePlayed.Total.add(p)
		if len(p.Game.Genres) == 0 {
			noGenre.add(p)
		}
		for _, genre := range p.Game.Genres {
			if genres[genre] == nil {
				genres[genre] = &PlayTime{}
			}
			genres[genre].add(p)
		}
	}

	if stats.Ratings.Count > 0 {
		average := math.Round(ratingTotal/float64(stats.Ratings.Count)*100) / 100
		stats.Ratings.Average = &average
	}

	// Maps have no order, so sort. make keeps empty lists as [] rather than null.
	stats.Completed.ByYear = make([]YearCount, 0, len(years))
	for _, year := range slices.Sorted(maps.Keys(years)) {
		stats.Completed.ByYear = append(stats.Completed.ByYear, YearCount{year, years[year]})
	}

	byGenre := make([]GenreTime, 0, len(genres)+1)
	for genre, time := range genres {
		byGenre = append(byGenre, GenreTime{&genre, *time})
	}
	slices.SortFunc(byGenre, func(a, b GenreTime) int {
		// cmp.Or returns the first comparison that is not a tie.
		return cmp.Or(cmp.Compare(b.Minutes, a.Minutes), cmp.Compare(a.Genre.Name, b.Genre.Name))
	})
	if noGenre.Minutes > 0 {
		byGenre = append(byGenre, GenreTime{nil, noGenre}) // always last
	}
	stats.TimePlayed.ByGenre = byGenre

	return stats
}
