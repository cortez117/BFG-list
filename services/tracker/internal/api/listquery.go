package api

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

// The parameters GET /api/playthroughs understands.
var listParams = []string{"sort", "order", "status", "platform", "genre", "started_year", "completed_year"}

// The values sort accepts. store.SortAdded is not here: it is what you get by
// leaving sort out.
var sortFields = []string{
	store.SortRating,
	store.SortTimeToBeat,
	store.SortStartedOn,
	store.SortCompletedOn,
	store.SortName,
	store.SortPlatform,
	store.SortGenre,
}

// parseListQuery reads the query string of GET /api/playthroughs, the part after
// the "?". Anything it does not understand is an error: ignoring a misspelled
// filter would quietly return the wrong list.
func parseListQuery(rawQuery string) (store.PlaythroughQuery, error) {
	// The defaults: everything, newest entry first.
	query := store.PlaythroughQuery{SortBy: store.SortAdded, Descending: true}
	none := store.PlaythroughQuery{}

	// url.Values is a map[string][]string, because a parameter can be repeated.
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return none, inputError("the query string is not valid")
	}
	for name := range values {
		if !slices.Contains(listParams, name) {
			return none, inputError(fmt.Sprintf("unknown query parameter %q", name))
		}
	}

	sort, given, err := single(values, "sort")
	if err != nil {
		return none, err
	}
	if given {
		if !slices.Contains(sortFields, sort) {
			return none, inputError("sort must be one of " + strings.Join(sortFields, ", "))
		}
		// A chosen sort goes upwards unless order says otherwise.
		query.SortBy, query.Descending = sort, false
	}

	order, given, err := single(values, "order")
	if err != nil {
		return none, err
	}
	if given {
		if order != "asc" && order != "desc" {
			return none, inputError("order must be asc or desc")
		}
		query.Descending = order == "desc"
	}

	for _, status := range values["status"] {
		if !slices.Contains(statuses, status) {
			return none, inputError("status must be one of " + strings.Join(statuses, ", "))
		}
		query.Statuses = append(query.Statuses, status)
	}

	if query.PlatformIDs, err = idList(values, "platform"); err != nil {
		return none, err
	}
	if query.GenreIDs, err = idList(values, "genre"); err != nil {
		return none, err
	}
	if query.StartedYear, err = year(values, "started_year"); err != nil {
		return none, err
	}
	if query.CompletedYear, err = year(values, "completed_year"); err != nil {
		return none, err
	}
	return query, nil
}

// single returns the value of a parameter that may be given at most once. given
// is false if it is absent.
func single(values url.Values, name string) (value string, given bool, err error) {
	switch list := values[name]; len(list) {
	case 0:
		return "", false, nil
	case 1:
		return list[0], true, nil
	default:
		return "", false, inputError(name + " can only be given once")
	}
}

// idList reads a repeatable parameter holding ids, such as genre=1&genre=4.
func idList(values url.Values, name string) ([]int64, error) {
	var ids []int64
	for _, text := range values[name] {
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil || id < 1 {
			return nil, inputError(name + " must be an id, a positive whole number")
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// year reads an optional year.
func year(values url.Values, name string) (*int, error) {
	text, given, err := single(values, name)
	if err != nil || !given {
		return nil, err
	}
	y, err := strconv.Atoi(text)
	if err != nil || y < minYear || y > maxYear {
		return nil, inputError(fmt.Sprintf("%s must be a year between %d and %d", name, minYear, maxYear))
	}
	return &y, nil
}
