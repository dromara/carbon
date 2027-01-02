package carbon_test

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

func TestCalendarRoundTripAtMidnightTransition(t *testing.T) {
	for _, tc := range []struct {
		zone, date, want string
	}{
		{"America/Santiago", "2024-09-08", "2024-09-08T01:00:00-03:00"},
		{"Asia/Kathmandu", "1986-01-01", "1986-01-01T00:15:00+05:45"},
		{"Asia/Gaza", "1996-09-20", "1996-09-20T00:00:00+03:00"},
		{"UTC", "2024-09-08", "2024-09-08T00:00:00Z"},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			noon := carbon.Parse(tc.date+" 12:00:00", tc.zone)
			if noon.Error != nil {
				t.Fatal(noon.Error)
			}
			for name, got := range map[string]time.Time{
				"lunar":   noon.Lunar().ToGregorian(tc.zone).Time,
				"persian": noon.Persian().ToGregorian(tc.zone).Time,
			} {
				if got.Format(time.RFC3339) != tc.want || got.Location().String() != tc.zone {
					t.Errorf("%s: got %v in %s, want %s in %s", name, got, got.Location(), tc.want, tc.zone)
				}
			}
		})
	}
}
