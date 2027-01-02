package lunar

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLunar_Festival_NewYearsEve(t *testing.T) {
	assert.Equal(t, "除夕", FromStdTime(time.Date(2024, 2, 9, 0, 0, 0, 0, time.UTC)).Festival())  // 30th
	assert.Equal(t, "除夕", FromStdTime(time.Date(2025, 1, 28, 0, 0, 0, 0, time.UTC)).Festival()) // 29th
	assert.Empty(t, FromStdTime(time.Date(2024, 2, 8, 0, 0, 0, 0, time.UTC)).Festival())        // 29th of 30

	// the day before every Spring Festival
	for year := minYear + 1; year <= maxYear; year++ {
		springFestival := NewLunar(year, 1, 1, false).ToGregorian().Time
		assert.Equal(t, "除夕", FromStdTime(springFestival.AddDate(0, 0, -1)).Festival(), year)
	}
}
