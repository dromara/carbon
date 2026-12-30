package carbon

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The French seasons carried a definite article ("Le Printemps", "L’été"),
// unlike every other name in the file and the seasons of every other locale,
// and "été" was the only one in lower case.
func TestLanguage_French_SeasonNames(t *testing.T) {
	seasons := map[string]string{
		"2020-04-01": "Printemps",
		"2020-07-01": "Été",
		"2020-10-01": "Automne",
		"2020-01-01": "Hiver",
	}
	for date, want := range seasons {
		got := Parse(date, UTC).SetLocale("fr").Season()
		assert.Equal(t, want, got)
		assert.False(t, strings.ContainsAny(got, " ’'"), "season %q carries an article", got)
	}
}
