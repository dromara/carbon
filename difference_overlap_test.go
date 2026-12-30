package carbon_test

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

func TestDiffInDaysBeforeSkippedDate(t *testing.T) {
	// Apia skipped December 30, 2011 when it crossed the date line.
	start := carbon.CreateFromDateTime(2011, 12, 29, 1, 0, 0, "Pacific/Apia")
	if start.Error != nil {
		t.Fatal(start.Error)
	}
	later := start.AddHour()
	for _, pair := range [][2]*carbon.Carbon{{start, start}, {start, later}, {later, start}} {
		if got := pair[0].DiffInDays(pair[1]); got != 0 {
			t.Errorf("%v to %v: got %d days, want 0", pair[0].StdTime(), pair[1].StdTime(), got)
		}
	}
}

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
