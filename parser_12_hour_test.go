package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_12HourWithoutZone(t *testing.T) {
	for _, tt := range []struct {
		value, timezone, want string
	}{
		{"2020-08-05 01:14:15 PM", UTC, "2020-08-05 13:14:15 +0000 UTC"},
		{"2020-08-05 01:14:15 AM", PRC, "2020-08-05 01:14:15 +0800 CST"},
		{"2020-08-05 12:00:00 AM", UTC, "2020-08-05 00:00:00 +0000 UTC"},
		{"2020-08-05 12:00 PM", UTC, "2020-08-05 12:00:00 +0000 UTC"},
		{"2020-8-5 1:14 PM", UTC, "2020-08-05 13:14:00 +0000 UTC"},
		{"8/5/2020 1:14:15 PM", UTC, "2020-08-05 13:14:15 +0000 UTC"},
		{"08/05/2020 01:14 PM", UTC, "2020-08-05 13:14:00 +0000 UTC"},
	} {
		c := Parse(tt.value, tt.timezone)
		assert.NoError(t, c.Error, tt.value)
		assert.Equal(t, tt.want, c.ToString(), tt.value)
	}

	for _, value := range []string{"2020-08-05 13:14:15 PM", "8/5/2020 13:14 PM"} {
		assert.Error(t, Parse(value).Error, value)
	}
}
