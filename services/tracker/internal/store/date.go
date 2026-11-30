package store

import (
	"encoding/json"
	"time"
)

// Date is a calendar day with no time of day, written "2026-09-01" in JSON.
//
// It embeds time.Time, so it gets all of that type's methods, and replaces the
// two JSON methods so the time of day is never shown or expected.
type Date struct {
	time.Time
}

// ParseDate reads a date written as year-month-day.
func ParseDate(s string) (Date, error) {
	// Go describes a date layout by showing how one fixed day would look:
	// time.DateOnly is "2006-01-02".
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, err
	}
	return Date{t}, nil
}

// MarshalJSON is called by encoding/json when writing a Date.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(time.DateOnly))
}

// UnmarshalJSON is called by encoding/json when reading a Date.
func (d *Date) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// toDate wraps a database date, keeping nil as nil.
func toDate(t *time.Time) *Date {
	if t == nil {
		return nil
	}
	return &Date{*t}
}

// fromDate is the reverse of toDate.
func fromDate(d *Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}
