package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLanguage_BengaliSpelling(t *testing.T) {
	c := Parse("2020-01-05 13:14:15", UTC).SetLocale("bn")

	assert.Equal(t, "জানুয়ারি", c.ToMonthString())
	assert.Equal(t, "3 ঘণ্টা", c.DiffInString(c.AddHours(3)))
}
