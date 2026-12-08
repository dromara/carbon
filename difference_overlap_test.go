package carbon_test

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

func TestCalendarDifferencesDuringRepeatedHour(t *testing.T) {
	// Berlin's 02:15 occurs twice. Start in the first occurrence, before
	// the clock goes back from 03:00 CEST to 02:00 CET.
	first := time.Date(2024, time.October, 27, 0, 15, 0, 0, time.UTC)
	at := func(elapsed time.Duration) *carbon.Carbon {
		c := carbon.CreateFromStdTime(first.Add(elapsed), "Europe/Berlin")
		if c.Error != nil {
			t.Fatal(c.Error)
		}
		return c
	}
	start := at(0)
	for _, tt := range []struct {
		from, to *carbon.Carbon
		days     int64
	}{
		{start, start, 0},
		{start, at(15 * time.Minute), 0},
		{at(15 * time.Minute), start, 0},
		{start, at(time.Hour), 0},
		{start, at(24 * time.Hour), 0},
		{start, at(25 * time.Hour), 1},
		{at(25 * time.Hour), start, -1},
	} {
		a, b := tt.from, tt.to
		if y, m, d := a.DiffInYears(b), a.DiffInMonths(b), a.DiffInDays(b); y != 0 || m != 0 || d != tt.days {
			t.Errorf("%v to %v: got %d years, %d months, %d days, want 0 years, 0 months, %d days", a.StdTime(), b.StdTime(), y, m, d, tt.days)
		}
	}
}
