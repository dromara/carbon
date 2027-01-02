package persian

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPersian_IsLeapYear_Empty(t *testing.T) {
	assert.False(t, new(Persian).IsLeapYear())
	assert.Equal(t, 0, new(Persian).DaysInYear())
	// before the first Persian year
	assert.False(t, FromStdTime(time.Date(500, 1, 1, 0, 0, 0, 0, time.UTC)).IsLeapYear())

	assert.True(t, NewPersian(1403, 12, 30).IsLeapYear())
	assert.False(t, NewPersian(1404, 1, 1).IsLeapYear())
}
