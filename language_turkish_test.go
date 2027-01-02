package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToShortWeekString_Turkish(t *testing.T) {
	sunday := Parse("2020-08-02", UTC).SetLocale("tr")

	for i, want := range []string{"Paz", "Pzt", "Sal", "Çar", "Per", "Cum", "Cmt"} {
		assert.Equal(t, want, sunday.AddDays(i).ToShortWeekString())
	}
	assert.Equal(t, "Çar", sunday.AddDays(3).Format("D"))
}
