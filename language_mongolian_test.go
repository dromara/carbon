package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_MongolianGenitive(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "3 жилийн өмнө", reference.SubYears(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 сарын өмнө", reference.SubMonths(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 долоо хоногийн өмнө", reference.SubWeeks(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 өдрийн өмнө", reference.SubDays(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 цагийн өмнө", reference.SubHours(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 минутын өмнө", reference.SubMinutes(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 секундын өмнө", reference.SubSeconds(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 жилийн дараа", reference.AddYears(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 сарын дараа", reference.AddMonths(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 долоо хоногийн дараа", reference.AddWeeks(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 өдрийн дараа", reference.AddDays(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 цагийн дараа", reference.AddHours(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 минутын дараа", reference.AddMinutes(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "3 секундын дараа", reference.AddSeconds(3).SetLocale("mn").DiffForHumans())
	assert.Equal(t, "1 цагийн өмнө", reference.SubHours(1).SetLocale("mn").DiffForHumans(reference))
	assert.Equal(t, "1 жилийн дараа", reference.AddYears(1).SetLocale("mn").DiffForHumans(reference))
	assert.Equal(t, "3 жил", reference.SetLocale("mn").DiffInString(reference.AddYears(3)))
}
