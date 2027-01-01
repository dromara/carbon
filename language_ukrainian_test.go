package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_UkrainianBeforeAfter(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "1 годину тому", reference.SubHours(1).SetLocale("uk").DiffForHumans())
	assert.Equal(t, "за 1 годину", reference.AddHours(1).SetLocale("uk").DiffForHumans())
	assert.Equal(t, "1 годину до", reference.SubHours(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 хвилину до", reference.SubMinutes(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 секунду до", reference.SubSeconds(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "21 годину до", reference.SubHours(21).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "5 годин до", reference.SubHours(5).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 годину після", reference.AddHours(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 хвилину після", reference.AddMinutes(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 секунду після", reference.AddSeconds(1).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "22 хвилини після", reference.AddMinutes(22).SetLocale("uk").DiffForHumans(reference))
	assert.Equal(t, "1 година", reference.SetLocale("uk").DiffInString(reference.AddHour()))
}
