package hebrew

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A leap year has Adar Aleph and Adar Bet. The first one used to be named
// plain "Adar", the name of the single Adar of a common year.
func TestHebrew_ToMonthString_LeapYearAdar(t *testing.T) {
	t.Run("leap year", func(t *testing.T) {
		first := NewHebrew(5784, 12, 14)
		assert.True(t, first.IsLeapYear())
		assert.Equal(t, "Adar Aleph", first.ToMonthString())
		assert.Equal(t, "Adar Aleph", first.ToMonthString(EnLocale))
		assert.Equal(t, "אדר א", first.ToMonthString(HeLocale))

		second := NewHebrew(5784, 13, 14)
		assert.Equal(t, "Adar Bet", second.ToMonthString(EnLocale))
		assert.Equal(t, "אדר ב", second.ToMonthString(HeLocale))
	})

	t.Run("common year", func(t *testing.T) {
		adar := NewHebrew(5785, 12, 14)
		assert.False(t, adar.IsLeapYear())
		assert.Equal(t, "Adar", adar.ToMonthString(EnLocale))
		assert.Equal(t, "אדר", adar.ToMonthString(HeLocale))
	})

	t.Run("from a gregorian date", func(t *testing.T) {
		// 2024-02-23 is 14 Adar Aleph 5784 (Purim Katan); 2024-03-24 is 14 Adar Bet (Purim).
		assert.Equal(t, "Adar Aleph", FromStdTime(time.Date(2024, 2, 23, 12, 0, 0, 0, time.UTC)).ToMonthString())
		assert.Equal(t, "Adar Bet", FromStdTime(time.Date(2024, 3, 24, 12, 0, 0, 0, time.UTC)).ToMonthString())
		// 2025-03-14 is 14 Adar 5785 (Purim).
		assert.Equal(t, "Adar", FromStdTime(time.Date(2025, 3, 14, 12, 0, 0, 0, time.UTC)).ToMonthString())
	})

	t.Run("invalid locale", func(t *testing.T) {
		assert.Empty(t, NewHebrew(5784, 12, 14).ToMonthString("xxx"))
	})
}
