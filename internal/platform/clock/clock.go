// Package clock provides the current time and the business timezone (WIB).
package clock

import (
	"fmt"
	"time"
)

// WIB is the business timezone. Every date rule (jatuh tempo, masa berlaku
// insentif) is evaluated on the WIB calendar date, never on the UTC date.
var WIB = mustLoad("Asia/Jakarta")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load timezone %s: %v", name, err))
	}
	return loc
}

// Clock returns the current time. Handlers depend on Clock instead of
// calling time.Now directly so tests can control "today".
type Clock interface {
	Now() time.Time
}

// System is the real wall clock.
type System struct{}

// Now returns the current wall-clock time.
func (System) Now() time.Time { return time.Now() }

// Fixed always returns the same instant. Use it in tests.
type Fixed struct{ T time.Time }

// Now returns the fixed instant.
func (f Fixed) Now() time.Time { return f.T }

// TanggalWIB returns the WIB calendar date of t, expressed as midnight UTC.
// That is the same shape pgx uses when scanning a DATE column, so the result
// can be compared directly with dates loaded from the database.
func TanggalWIB(t time.Time) time.Time {
	y, m, d := t.In(WIB).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
