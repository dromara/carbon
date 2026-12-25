package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// "पहले" (ago, before) and "बाद" (from now, after) are postpositions, and a
// Hindi noun in front of a postposition takes the oblique case. Masculine
// nouns in -ā change to -e: "1 घंटे पहले", "1 महीने बाद", not "1 घंटा पहले".
func TestLanguage_Hindi_ObliqueBeforePostposition(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC).SetLocale("hi")
	SetTestNow(reference)
	defer ClearTestNow()

	hourAgo := reference.Copy().SubHours(1)
	assert.Equal(t, "1 घंटे पहले", hourAgo.DiffForHumans())
	assert.Equal(t, "1 घंटे पहले", hourAgo.DiffForHumans(reference))
	hourLater := reference.Copy().AddHours(1)
	assert.Equal(t, "1 घंटे बाद", hourLater.DiffForHumans())
	assert.Equal(t, "1 घंटे बाद", hourLater.DiffForHumans(reference))

	monthAgo := reference.Copy().SubMonths(1)
	assert.Equal(t, "1 महीने पहले", monthAgo.DiffForHumans())
	assert.Equal(t, "1 महीने पहले", monthAgo.DiffForHumans(reference))
	monthLater := reference.Copy().AddMonths(1)
	assert.Equal(t, "1 महीने बाद", monthLater.DiffForHumans())
	assert.Equal(t, "1 महीने बाद", monthLater.DiffForHumans(reference))

	// The plural already has this form.
	assert.Equal(t, "3 घंटे पहले", reference.Copy().SubHours(3).DiffForHumans())
	assert.Equal(t, "3 महीने बाद", reference.Copy().AddMonths(3).DiffForHumans())

	// Without a postposition the direct case stays.
	assert.Equal(t, "1 घंटा", hourAgo.DiffAbsInString(reference))
	assert.Equal(t, "1 महीना", monthAgo.DiffAbsInString(reference))

	// The other units do not change in the oblique singular.
	assert.Equal(t, "1 दिन पहले", reference.Copy().SubDays(1).DiffForHumans())
	assert.Equal(t, "1 वर्ष पहले", reference.Copy().SubYears(1).DiffForHumans())
}
