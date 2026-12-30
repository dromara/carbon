package persian

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Tuesday is one word in Persian, written with a zero-width non-joiner
// (U+200C) between its two parts, as in lang/fa.json. It used to be written
// with a space, which lets the name break across lines and fails comparisons
// with the standard spelling.
func TestPersian_ToWeekString_Tuesday(t *testing.T) {
	const tuesday = "سه\u200cشنبه"

	p := FromStdTime(time.Date(2024, 8, 6, 0, 0, 0, 0, time.UTC)) // a Tuesday
	assert.Equal(t, "Seshanbeh", p.ToWeekString(EnLocale))
	assert.Equal(t, tuesday, p.ToWeekString(FaLocale))

	for i, name := range FaWeeks {
		assert.False(t, strings.ContainsAny(name, " \t"), "FaWeeks[%d] = %q contains a space", i, name)
	}
}
