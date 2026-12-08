package api

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// parseListQuery is a plain function, so it can be tested without a database or
// an HTTP request.
func TestParseListQuery(t *testing.T) {
	year := func(y int) *int { return &y }

	tests := []struct {
		name  string
		query string
		want  store.PlaythroughQuery
	}{
		{"defaults", "", store.PlaythroughQuery{SortBy: store.SortAdded, Descending: true}},
		{"order alone flips the default", "order=asc", store.PlaythroughQuery{SortBy: store.SortAdded}},
		{"sort goes upwards", "sort=rating", store.PlaythroughQuery{SortBy: store.SortRating}},
		{"sort downwards", "order=desc&sort=rating", store.PlaythroughQuery{SortBy: store.SortRating, Descending: true}},
		{
			"every filter",
			"status=playing&status=completed&platform=1&platform=2&genre=3&started_year=2025&completed_year=2026",
			store.PlaythroughQuery{
				Statuses:      []string{"playing", "completed"},
				PlatformIDs:   []int64{1, 2},
				GenreIDs:      []int64{3},
				StartedYear:   year(2025),
				CompletedYear: year(2026),
				SortBy:        store.SortAdded,
				Descending:    true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseListQuery(tt.query)
			if err != nil {
				t.Fatalf("parseListQuery(%q): %v", tt.query, err)
			}
			// DeepEqual compares what the pointers and slices hold.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseListQuery(%q) = %+v, want %+v", tt.query, got, tt.want)
			}
		})
	}
}

func TestListQueryErrors(t *testing.T) {
	// A bad query is rejected before the database is used, so none is needed.
	router := NewRouter(nil, nil, discardLogger())

	tests := []struct {
		query       string
		wantMessage string
	}{
		{"stauts=playing", "unknown query parameter"},
		{"sort=price", "sort must be one of"},
		{"sort=added", "sort must be one of"},
		{"sort=", "sort must be one of"},
		{"sort=name&sort=rating", "only be given once"},
		{"order=up", "order must be asc or desc"},
		{"order=asc&order=desc", "only be given once"},
		{"status=paused", "status must be one of"},
		{"status=playing&status=", "status must be one of"},
		{"platform=PC", "platform must be an id"},
		{"genre=0", "genre must be an id"},
		{"genre=1,2", "genre must be an id"},
		{"started_year=last", "started_year must be a year"},
		{"completed_year=26", "completed_year must be a year"},
		{"started_year=2025&started_year=2026", "only be given once"},
		{"sort=%zz", "not valid"},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := send(t, router, http.MethodGet, "/api/playthroughs?"+tt.query, "")

			body := decode[errorBody](t, rec, http.StatusBadRequest)
			if !strings.Contains(body.Error.Message, tt.wantMessage) {
				t.Errorf("message = %q, want it to mention %q", body.Error.Message, tt.wantMessage)
			}
		})
	}
}

// seedList creates a small library where every sort gives a different order.
//
//	id  game     genres               minutes  platform  status     started     completed   rating
//	1   alpha    Puzzle               600      PC        completed  2025-01-10  2025-02-01  7
//	2   Bravo    Adventure, Fighting  100      Mac       playing    2026-03-01  -           9.5
//	3   charlie  -                    -        -         backlog    -           -           -
//	4   alpha    Puzzle               600      Mac       completed  2024-12-20  2026-01-05  9
//
// Genre ids: 1 Adventure, 4 Fighting, 12 Puzzle. Platform ids: 1 PC, 2 Mac.
func seedList(t *testing.T, router http.Handler) {
	t.Helper()
	createTestGame(t, router, `{"name": "alpha", "genre_ids": [12], "time_to_beat_minutes": 600}`)
	createTestGame(t, router, `{"name": "Bravo", "genre_ids": [4, 1], "time_to_beat_minutes": 100}`)
	createTestGame(t, router, `{"name": "charlie"}`)

	createTestPlaythrough(t, router, `{"game_id": 1, "platform_id": 1, "status": "completed",
		"started_on": "2025-01-10", "completed_on": "2025-02-01", "rating": 7}`)
	createTestPlaythrough(t, router, `{"game_id": 2, "platform_id": 2, "status": "playing",
		"started_on": "2026-03-01", "rating": 9.5}`)
	createTestPlaythrough(t, router, `{"game_id": 3}`)
	createTestPlaythrough(t, router, `{"game_id": 1, "platform_id": 2, "status": "completed",
		"started_on": "2024-12-20", "completed_on": "2026-01-05", "rating": 9}`)
}

func TestSortAndFilterPlaythroughs(t *testing.T) {
	router := newTestRouter(t)
	seedList(t, router)

	tests := []struct {
		query string
		want  []int64 // playthrough ids, in order
	}{
		{"", []int64{4, 3, 2, 1}},
		{"order=asc", []int64{1, 2, 3, 4}},

		// Rows without the value come last in both directions. Ties are broken by
		// name, then id.
		{"sort=rating", []int64{1, 4, 2, 3}},
		{"sort=rating&order=desc", []int64{2, 4, 1, 3}},
		{"sort=time_to_beat", []int64{2, 1, 4, 3}},
		{"sort=time_to_beat&order=desc", []int64{1, 4, 2, 3}},
		{"sort=started_on", []int64{4, 1, 2, 3}},
		{"sort=started_on&order=desc", []int64{2, 1, 4, 3}},
		{"sort=completed_on", []int64{1, 4, 2, 3}},
		{"sort=completed_on&order=desc", []int64{4, 1, 2, 3}},
		{"sort=name", []int64{1, 4, 2, 3}}, // capitals do not matter
		{"sort=name&order=desc", []int64{3, 2, 1, 4}},
		{"sort=platform", []int64{4, 2, 1, 3}}, // Mac before PC
		{"sort=platform&order=desc", []int64{1, 4, 2, 3}},
		{"sort=genre", []int64{2, 1, 4, 3}}, // Adventure before Puzzle
		{"sort=genre&order=desc", []int64{1, 4, 2, 3}},

		{"status=playing", []int64{2}},
		{"status=playing&status=backlog", []int64{3, 2}},
		{"platform=2", []int64{4, 2}},
		{"platform=1&platform=2", []int64{4, 2, 1}},
		{"genre=4", []int64{2}},
		{"genre=1&genre=4", []int64{2}}, // matching two genres lists it once
		{"genre=4&genre=12", []int64{4, 2, 1}},
		{"genre=999", []int64{}},
		{"started_year=2025", []int64{1}},
		{"completed_year=2026", []int64{4}},
		{"started_year=2024&completed_year=2026", []int64{4}},
		{"started_year=2025&completed_year=2026", []int64{}},

		// Different filters must all match, and combine with sorting.
		{"genre=12&platform=2", []int64{4}},
		{"status=completed&sort=rating&order=desc", []int64{4, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := send(t, router, http.MethodGet, "/api/playthroughs?"+tt.query, "")
			list := decode[[]store.PlaythroughSummary](t, rec, http.StatusOK)

			ids := []int64{}
			for _, p := range list {
				ids = append(ids, p.ID)
			}
			if !slices.Equal(ids, tt.want) {
				t.Errorf("ids = %v, want %v", ids, tt.want)
			}
		})
	}
}
