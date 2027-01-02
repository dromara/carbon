package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_KazakhAblative(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "3 жыл бұрын", reference.SubYears(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 жылдан кейін", reference.AddYears(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 айдан кейін", reference.AddMonths(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 аптадан кейін", reference.AddWeeks(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 күннен кейін", reference.AddDays(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 сағаттан кейін", reference.AddHours(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 минуттан кейін", reference.AddMinutes(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "3 секундтан кейін", reference.AddSeconds(3).SetLocale("kk").DiffForHumans())
	assert.Equal(t, "1 сағат бұрын", reference.SubHours(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 жылдан кейін", reference.AddYears(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 айдан кейін", reference.AddMonths(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 аптадан кейін", reference.AddWeeks(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 күннен кейін", reference.AddDays(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 сағаттан кейін", reference.AddHours(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 минуттан кейін", reference.AddMinutes(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "1 секундтан кейін", reference.AddSeconds(1).SetLocale("kk").DiffForHumans(reference))
	assert.Equal(t, "3 жыл", reference.SetLocale("kk").DiffInString(reference.AddYears(3)))
}
