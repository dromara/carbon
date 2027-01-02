package julian

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A Julian day has fewer than seven digits before the year -1975.
func TestFromStdTime_EarlyYears(t *testing.T) {
	assert.Equal(t, 0.0, FromStdTime(time.Date(-4712, 1, 1, 12, 0, 0, 0, time.UTC)).JD())
	assert.Equal(t, 1.0, FromStdTime(time.Date(-4712, 1, 2, 12, 0, 0, 0, time.UTC)).JD())
	assert.Equal(t, -2400000.5, FromStdTime(time.Date(-4712, 1, 1, 12, 0, 0, 0, time.UTC)).MJD())

	for _, year := range []int{-4711, -4000, -2000, -1976, -1975, -1974, -1000, 1, 1500, 2024} {
		want := time.Date(year, 3, 1, 12, 0, 0, 0, time.UTC)
		assert.Equal(t, want.String(), FromStdTime(want).ToGregorian().String(), "year %d", year)
	}
}
