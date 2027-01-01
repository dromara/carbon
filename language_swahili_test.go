package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Swahili writes the number after the unit, so the sign of a negative count
// belongs in front of the number and not in front of the unit.
func TestDiffInString_SwahiliNegativeSingular(t *testing.T) {
	end := Parse("2020-08-05 13:14:15", UTC).SetLocale("sw")

	assert.Equal(t, "mwaka 1", end.SubYears(1).DiffInString(end))
	assert.Equal(t, "mwaka -1", end.AddYears(1).DiffInString(end))
	assert.Equal(t, "miaka -3", end.AddYears(3).DiffInString(end))
	assert.Equal(t, "mwezi 1", end.SubMonths(1).DiffInString(end))
	assert.Equal(t, "mwezi -1", end.AddMonths(1).DiffInString(end))
	assert.Equal(t, "miezi -3", end.AddMonths(3).DiffInString(end))
	assert.Equal(t, "wiki 1", end.SubWeeks(1).DiffInString(end))
	assert.Equal(t, "wiki -1", end.AddWeeks(1).DiffInString(end))
	assert.Equal(t, "wiki -3", end.AddWeeks(3).DiffInString(end))
	assert.Equal(t, "siku 1", end.SubDays(1).DiffInString(end))
	assert.Equal(t, "siku -1", end.AddDays(1).DiffInString(end))
	assert.Equal(t, "siku -3", end.AddDays(3).DiffInString(end))
	assert.Equal(t, "saa 1", end.SubHours(1).DiffInString(end))
	assert.Equal(t, "saa -1", end.AddHours(1).DiffInString(end))
	assert.Equal(t, "saa -3", end.AddHours(3).DiffInString(end))
	assert.Equal(t, "dakika 1", end.SubMinutes(1).DiffInString(end))
	assert.Equal(t, "dakika -1", end.AddMinutes(1).DiffInString(end))
	assert.Equal(t, "dakika -3", end.AddMinutes(3).DiffInString(end))
	assert.Equal(t, "sekunde 1", end.SubSeconds(1).DiffInString(end))
	assert.Equal(t, "sekunde -1", end.AddSeconds(1).DiffInString(end))
	assert.Equal(t, "sekunde -3", end.AddSeconds(3).DiffInString(end))
}
