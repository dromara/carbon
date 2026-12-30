package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// After a number Afrikaans keeps "jaar" and "uur" in the singular: "5 jaar",
// "3 uur". The plurals "jare" and "ure" are only used without a number.
func TestLanguage_Afrikaans_YearAndHourAfterNumber(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC).SetLocale("af")

	assert.Equal(t, "1 jaar voor", reference.Copy().SubYears(1).DiffForHumans(reference))
	assert.Equal(t, "5 jaar voor", reference.Copy().SubYears(5).DiffForHumans(reference))
	assert.Equal(t, "5 jaar na", reference.Copy().AddYears(5).DiffForHumans(reference))
	assert.Equal(t, "1 uur voor", reference.Copy().SubHours(1).DiffForHumans(reference))
	assert.Equal(t, "3 uur voor", reference.Copy().SubHours(3).DiffForHumans(reference))
	assert.Equal(t, "3 uur na", reference.Copy().AddHours(3).DiffForHumans(reference))

	// The other units do take a plural after a number.
	assert.Equal(t, "2 maande voor", reference.Copy().SubMonths(2).DiffForHumans(reference))
	assert.Equal(t, "2 weke voor", reference.Copy().SubWeeks(2).DiffForHumans(reference))
	assert.Equal(t, "2 dae voor", reference.Copy().SubDays(2).DiffForHumans(reference))
	assert.Equal(t, "2 minute voor", reference.Copy().SubMinutes(2).DiffForHumans(reference))
	assert.Equal(t, "2 sekondes voor", reference.Copy().SubSeconds(2).DiffForHumans(reference))
}
