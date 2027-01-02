package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_ISO8601WithoutSeconds(t *testing.T) {
	for _, tt := range []struct {
		value, timezone, want string
	}{
		{"2020-08-05T13:14", UTC, "2020-08-05 13:14:00 +0000 UTC"},
		{"2020-08-05T13:14", PRC, "2020-08-05 13:14:00 +0800 CST"},
		{"2020-08-05T13:14Z", PRC, "2020-08-05 21:14:00 +0800 CST"},
		{"2020-08-05T13:14+08:00", UTC, "2020-08-05 05:14:00 +0000 UTC"},
		{"2020-08-05T13:14+0800", UTC, "2020-08-05 05:14:00 +0000 UTC"},
		{"2020-08-05T13:14:15", UTC, "2020-08-05 13:14:15 +0000 UTC"},
	} {
		c := Parse(tt.value, tt.timezone)
		assert.NoError(t, c.Error, tt.value)
		assert.Equal(t, tt.want, c.ToString(), tt.value)
	}

	for _, value := range []string{"2020-08-05T24:14", "2020-08-05T13:60"} {
		assert.Error(t, Parse(value).Error, value)
	}
}
