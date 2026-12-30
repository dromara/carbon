package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Dutch writes the names of days and seasons in lower case, like the names of
// months. The month names and the short day names were already lower case; the
// full day names and the seasons were capitalised.
func TestLanguage_Dutch_LowercaseNames(t *testing.T) {
	c := Parse("2020-08-05 13:14:15", UTC).SetLocale("nl") // a Wednesday in summer
	assert.Equal(t, "woensdag", c.ToWeekString())
	assert.Equal(t, "wo", c.ToShortWeekString())
	assert.Equal(t, "augustus", c.ToMonthString())
	assert.Equal(t, "zomer", c.Season())
	assert.Equal(t, "woensdag 5 augustus 2020", c.Format("l j F Y"))

	days := []string{"zondag", "maandag", "dinsdag", "woensdag", "donderdag", "vrijdag", "zaterdag"}
	sunday := Parse("2020-08-02 13:14:15", UTC).SetLocale("nl")
	for i, want := range days {
		assert.Equal(t, want, sunday.Copy().AddDays(i).ToWeekString())
	}

	seasons := map[string]string{"2020-04-01": "lente", "2020-07-01": "zomer", "2020-10-01": "herfst", "2020-01-01": "winter"}
	for date, want := range seasons {
		assert.Equal(t, want, Parse(date, UTC).SetLocale("nl").Season())
	}
}
