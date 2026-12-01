package api

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Years accepted for release years and playthrough dates.
const (
	minYear = 1950
	maxYear = 2100
)

// inputError is a problem with what the client sent; its text is shown to them.
type inputError string

func (e inputError) Error() string { return string(e) }

// checkText rejects text that is too long, or that contains the zero character,
// which Postgres cannot store.
func checkText(field, text string, maxLength int) error {
	// A rune is one character; len(text) would count bytes instead.
	if utf8.RuneCountInString(text) > maxLength {
		return inputError(fmt.Sprintf("%s must be at most %d characters", field, maxLength))
	}
	if strings.ContainsRune(text, 0) {
		return inputError(field + " cannot contain the zero character")
	}
	return nil
}
