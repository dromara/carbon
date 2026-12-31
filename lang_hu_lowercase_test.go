package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Hungarian writes the names of days and seasons in lower case, like the names
// of months. The month names were already lower case; the day names and the
// seasons were capitalised.
func TestLanguage_Hungarian_LowercaseNames(t *testing.T) {
	c := Parse("2020-08-05 13:14:15", UTC).SetLocale("hu") // a Wednesday in summer
	assert.Equal(t, "szerda", c.ToWeekString())
	assert.Equal(t, "sze", c.ToShortWeekString())
	assert.Equal(t, "augusztus", c.ToMonthString())
	assert.Equal(t, "nyár", c.Season())
	assert.Equal(t, "2020. augusztus 5., szerda", c.Format("Y. F j., l"))

	days := []string{"vasárnap", "hétfő", "kedd", "szerda", "csütörtök", "péntek", "szombat"}
	short := []string{"vas", "hét", "ke", "sze", "csü", "pé", "szo"}
	sunday := Parse("2020-08-02 13:14:15", UTC).SetLocale("hu")
	for i := range days {
		assert.Equal(t, days[i], sunday.Copy().AddDays(i).ToWeekString())
		assert.Equal(t, short[i], sunday.Copy().AddDays(i).ToShortWeekString())
	}

	seasons := map[string]string{"2020-04-01": "tavasz", "2020-07-01": "nyár", "2020-10-01": "ősz", "2020-01-01": "tél"}
	for date, want := range seasons {
		assert.Equal(t, want, Parse(date, UTC).SetLocale("hu").Season())
	}
}
