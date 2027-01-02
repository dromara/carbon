package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetFormat_Empty(t *testing.T) {
	defer ResetDefault()

	c := SetFormat("")
	assert.EqualError(t, c.Error, ErrEmptyFormat().Error())
	assert.Equal(t, NewCarbon().SetFormat("").Error, c.Error)
	assert.Equal(t, DateTimeLayout, DefaultLayout)

	assert.NoError(t, SetFormat("Y/m/d").Error)
	assert.Equal(t, "2006/01/02", DefaultLayout)
}
