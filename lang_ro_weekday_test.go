package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Saturday was spelled "Sîmbătă", the orthography used before the 1993 reform.
// The current spelling writes the sound inside a word with "â": "Sâmbătă".
func TestLanguage_Romanian_Saturday(t *testing.T) {
	saturday := Parse("2020-08-08 13:14:15", UTC).SetLocale("ro")
	assert.Equal(t, "Sâmbătă", saturday.ToWeekString())
	assert.Equal(t, "Sâm", saturday.ToShortWeekString())
	assert.Equal(t, "Sâmbătă", saturday.Format("l"))
	assert.Equal(t, "Sâm", saturday.Format("D"))

	sunday := Parse("2020-08-09 13:14:15", UTC).SetLocale("ro")
	assert.Equal(t, "Duminică", sunday.ToWeekString())
	assert.Equal(t, "Dum", sunday.ToShortWeekString())
}
