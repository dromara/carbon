package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_PolishBeforeAfter(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "1 godzinę temu", reference.SubHours(1).SetLocale("pl").DiffForHumans())
	assert.Equal(t, "za 1 godzinę", reference.AddHours(1).SetLocale("pl").DiffForHumans())
	assert.Equal(t, "1 godzinę przed", reference.SubHours(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 minutę przed", reference.SubMinutes(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 sekundę przed", reference.SubSeconds(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "3 godziny przed", reference.SubHours(3).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "5 godzin przed", reference.SubHours(5).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 godzinę po", reference.AddHours(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 minutę po", reference.AddMinutes(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 sekundę po", reference.AddSeconds(1).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "22 minuty po", reference.AddMinutes(22).SetLocale("pl").DiffForHumans(reference))
	assert.Equal(t, "1 godzina", reference.SetLocale("pl").DiffInString(reference.AddHour()))
}
