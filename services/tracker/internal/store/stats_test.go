package store

import (
	"encoding/json"
	"testing"
)

func TestSummariseNothing(t *testing.T) {
	got, err := json.Marshal(summarise(nil))
	if err != nil {
		t.Fatal(err)
	}

	// Empty lists must be [] and an average of nothing null.
	want := `{"completed":{"total":0,"by_year":[],"undated":0},` +
		`"ratings":{"average":null,"count":0},` +
		`"time_played":{"total":{"minutes":0,"estimated_minutes":0},"uncounted_completed":0,"by_genre":[]}}`
	if string(got) != want {
		t.Errorf("got %s", got)
	}
}

func TestSummarise(t *testing.T) {
	on := func(day string) *Date {
		date, err := ParseDate(day)
		if err != nil {
			t.Fatal(err)
		}
		return &date
	}
	minutes := func(n int) *int { return &n }
	rating := func(n float64) *float64 { return &n }
	puzzle, rpg := Genre{12, "Puzzle"}, Genre{16, "RPG"}
	both := Game{Genres: []Genre{puzzle, rpg}}
	onlyRPG := Game{Genres: []Genre{rpg}}

	got, err := json.Marshal(summarise([]Playthrough{
		// Recorded time, counted in both of the game's genres.
		{Status: StatusCompleted, CompletedOn: on("2026-02-01"), Rating: rating(8), MinutesPlayed: minutes(100), Game: both},
		// Estimated time.
		{Status: StatusCompleted, CompletedOn: on("2024-12-31"), Rating: rating(9), EstimatedMinutesPlayed: minutes(300), Game: onlyRPG},
		// Completed, but with no year and no time at all.
		{Status: StatusCompleted, Game: onlyRPG},
		// Not completed: its time and rating count, but it is not a completion.
		{Status: StatusDropped, Rating: rating(3), MinutesPlayed: minutes(50), Game: Game{}},
		{Status: StatusBacklog, Game: both},
	}))
	if err != nil {
		t.Fatal(err)
	}

	want := `{"completed":{"total":3,"by_year":[{"year":2024,"count":1},{"year":2026,"count":1}],"undated":1},` +
		`"ratings":{"average":6.67,"count":3},` +
		`"time_played":{"total":{"minutes":450,"estimated_minutes":300},"uncounted_completed":1,"by_genre":[` +
		`{"genre":{"id":16,"name":"RPG"},"minutes":400,"estimated_minutes":300},` +
		`{"genre":{"id":12,"name":"Puzzle"},"minutes":100,"estimated_minutes":0},` +
		`{"genre":null,"minutes":50,"estimated_minutes":0}]}}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
