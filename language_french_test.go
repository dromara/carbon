package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_FrenchBeforeAfter(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "il y a 3 jours", reference.SubDays(3).SetLocale("fr").DiffForHumans())
	assert.Equal(t, "dans 3 jours", reference.AddDays(3).SetLocale("fr").DiffForHumans())
	assert.Equal(t, "1 an avant", reference.SubYears(1).SetLocale("fr").DiffForHumans(reference))
	assert.Equal(t, "3 heures avant", reference.SubHours(3).SetLocale("fr").DiffForHumans(reference))
	assert.Equal(t, "1 an après", reference.AddYears(1).SetLocale("fr").DiffForHumans(reference))
	assert.Equal(t, "3 heures après", reference.AddHours(3).SetLocale("fr").DiffForHumans(reference))
}
