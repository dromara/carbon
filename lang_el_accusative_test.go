package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The Greek "ago", "from now", "before" and "after" phrases take the accusative.
// Masculine nouns in -ς drop it in the accusative singular: "σε 1 μήνα",
// "1 χρόνο πριν", not "σε 1 μήνας", "1 χρόνος πριν".
func TestLanguage_Greek_AccusativeInRelativePhrases(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC).SetLocale("el")
	SetTestNow(reference)
	defer ClearTestNow()

	monthAgo := reference.Copy().SubMonths(1)
	assert.Equal(t, "1 μήνα πριν", monthAgo.DiffForHumans())
	assert.Equal(t, "1 μήνα πριν", monthAgo.DiffForHumans(reference))
	monthLater := reference.Copy().AddMonths(1)
	assert.Equal(t, "σε 1 μήνα", monthLater.DiffForHumans())
	assert.Equal(t, "1 μήνα μετά", monthLater.DiffForHumans(reference))

	yearAgo := reference.Copy().SubYears(1)
	assert.Equal(t, "1 χρόνο πριν", yearAgo.DiffForHumans())
	assert.Equal(t, "1 χρόνο πριν", yearAgo.DiffForHumans(reference))
	yearLater := reference.Copy().AddYears(1)
	assert.Equal(t, "σε 1 χρόνο", yearLater.DiffForHumans())
	assert.Equal(t, "1 χρόνο μετά", yearLater.DiffForHumans(reference))

	// The plural is the same in both cases.
	assert.Equal(t, "3 μήνες πριν", reference.Copy().SubMonths(3).DiffForHumans())
	assert.Equal(t, "σε 3 χρόνια", reference.Copy().AddYears(3).DiffForHumans())

	// On its own the unit stays in the nominative.
	assert.Equal(t, "1 μήνας", monthAgo.DiffAbsInString(reference))
	assert.Equal(t, "1 χρόνος", yearAgo.DiffAbsInString(reference))
}
