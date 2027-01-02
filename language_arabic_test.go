package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffForHumans_ArabicSeconds(t *testing.T) {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	defer ClearTestNow()

	assert.Equal(t, "قبل 3 ثوانٍ", reference.SubSeconds(3).SetLocale("ar").DiffForHumans())
	assert.Equal(t, "قبل 10 ثوانٍ", reference.SubSeconds(10).SetLocale("ar").DiffForHumans())
	assert.Equal(t, "قبل 11 ثانية", reference.SubSeconds(11).SetLocale("ar").DiffForHumans())
	assert.Equal(t, "خلال 3 ثوانٍ", reference.AddSeconds(3).SetLocale("ar").DiffForHumans())
	assert.Equal(t, "5 ثوانٍ", reference.SetLocale("ar").DiffInString(reference.AddSeconds(5)))
}
