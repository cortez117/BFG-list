package api

import "strings"

// Years accepted for release years and playthrough dates.
const (
	minYear = 1950
	maxYear = 2100
)

// inputError is a problem with what the client sent; its text is shown to them.
type inputError string

func (e inputError) Error() string { return string(e) }

// checkText rejects the zero character, which Postgres cannot store in text.
func checkText(field, text string) error {
	if strings.ContainsRune(text, 0) {
		return inputError(field + " cannot contain the zero character")
	}
	return nil
}
