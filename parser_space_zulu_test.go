package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_SpaceSeparatedZulu(t *testing.T) {
	for _, tt := range []struct {
		value, timezone, want string
	}{
		{"2020-08-05 13:14:15Z", UTC, "2020-08-05 13:14:15 +0000 UTC"},
		{"2020-08-05 13:14:15Z", PRC, "2020-08-05 21:14:15 +0800 CST"},
		{"2020-08-05 13:14:15.999Z", UTC, "2020-08-05 13:14:15.999 +0000 UTC"},
		{"2020-08-05 13:14:15+08:00", UTC, "2020-08-05 05:14:15 +0000 UTC"},
	} {
		c := Parse(tt.value, tt.timezone)
		assert.NoError(t, c.Error, tt.value)
		assert.Equal(t, tt.want, c.ToString(), tt.value)
	}
}
