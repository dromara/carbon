package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_ISO8601Basic(t *testing.T) {
	for _, tt := range []struct {
		value, timezone, want string
	}{
		{"20200805T131415", UTC, "2020-08-05 13:14:15 +0000 UTC"},
		{"20200805T131415", PRC, "2020-08-05 13:14:15 +0800 CST"},
		{"20200805T131415Z", PRC, "2020-08-05 21:14:15 +0800 CST"},
		{"20200805T131415+0800", UTC, "2020-08-05 05:14:15 +0000 UTC"},
		{"20200805T131415+08:00", UTC, "2020-08-05 05:14:15 +0000 UTC"},
		{"20200805T131415.999Z", UTC, "2020-08-05 13:14:15.999 +0000 UTC"},
	} {
		c := Parse(tt.value, tt.timezone)
		assert.NoError(t, c.Error, tt.value)
		assert.Equal(t, tt.want, c.ToString(), tt.value)
	}

	for _, value := range []string{"20201305T131415"} {
		assert.Error(t, Parse(value).Error, value)
	}
}
