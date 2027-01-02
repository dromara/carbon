package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_Norwegian(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "for 3 dager siden", reference.SubDays(3).SetLocale("nb").DiffForHumans())
	assert.Equal(t, "for 1 time siden", reference.SubHours(1).SetLocale("nb").DiffForHumans())
	assert.Equal(t, "om 3 dager", reference.AddDays(3).SetLocale("nb").DiffForHumans())
	assert.Equal(t, "3 dager før", reference.SubDays(3).SetLocale("nb").DiffForHumans(reference))
	assert.Equal(t, "3 dager etter", reference.AddDays(3).SetLocale("nb").DiffForHumans(reference))
}
