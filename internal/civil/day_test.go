package civil

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestFirstOffsetChange(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unchanged offset", func(t *testing.T) {
		from := time.Date(2026, 1, 1, 12, 0, 0, 0, loc)
		to := from.Add(30 * time.Minute)
		if got := FirstOffsetChange(from, to); !got.Equal(from) {
			t.Fatalf("FirstOffsetChange = %v; want %v", got, from)
		}
	})

	t.Run("transition in range", func(t *testing.T) {
		from := time.Date(2026, 3, 8, 1, 0, 0, 0, loc)
		to := time.Date(2026, 3, 8, 4, 0, 0, 0, loc)
		got := FirstOffsetChange(from, to)
		want := time.Date(2026, 3, 8, 3, 0, 0, 0, loc)
		if !got.Equal(want) {
			t.Fatalf("FirstOffsetChange = %v; want %v", got, want)
		}
		if _, offset := got.Zone(); offset != -4*60*60 {
			t.Fatalf("transition offset = %d; want -14400", offset)
		}
	})
}

func TestStartOfDay(t *testing.T) {
	for _, tc := range []struct {
		zone  string
		year  int
		month time.Month
		day   int
		want  string
	}{
		{"UTC", 2024, time.September, 8, "2024-09-08T00:00:00Z"},
		{"America/Santiago", 2024, time.September, 8, "2024-09-08T01:00:00-03:00"},
		{"Asia/Gaza", 1996, time.September, 20, "1996-09-20T00:00:00+03:00"},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := StartOfDay(tc.year, tc.month, tc.day, loc).Format(time.RFC3339); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.zone, got, tc.want)
		}
	}
}
