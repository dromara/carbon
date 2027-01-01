package carbon

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSetLocationKeepsLocation(t *testing.T) {
	t.Cleanup(ResetDefault)

	for _, tt := range []struct {
		name   string
		offset int
	}{
		{"UTC+9:30", 34200}, // not a timezone name
		{"CST", 8 * 3600},   // not a timezone name
		{"EST", -4 * 3600},  // a timezone name with another offset
		{"UTC", 3600},       // a timezone name with another offset
		{"", 3600},          // what time.Parse returns for "+01:00"
	} {
		t.Run(tt.name, func(t *testing.T) {
			ResetDefault()
			loc := time.FixedZone(tt.name, tt.offset)
			assert.NoError(t, SetLocation(loc).Error)
			assert.Equal(t, tt.name, DefaultTimezone)

			want := time.Date(2020, 8, 5, 13, 14, 15, 0, loc)
			midnight := time.Date(2020, 8, 5, 0, 0, 0, 0, loc)

			var timestamp Timestamp
			assert.NoError(t, json.Unmarshal([]byte("1596604455"), &timestamp))
			assert.Equal(t, tt.offset, timestamp.ZoneOffset())
			assert.Equal(t, int64(1596604455), timestamp.Timestamp())

			var datetime DateTime
			assert.NoError(t, json.Unmarshal([]byte(`"2020-08-05 13:14:15"`), &datetime))
			assert.Equal(t, want.Unix(), datetime.Timestamp())

			now := Now()
			assert.NoError(t, now.Error)
			assert.Equal(t, tt.offset, now.ZoneOffset())
			assert.Equal(t, tt.offset, NewCarbon().ZoneOffset())

			for name, c := range map[string]*Carbon{
				"Parse":              Parse("2020-08-05 13:14:15"),
				"ParseByLayout":      ParseByLayout("2020-08-05 13:14:15", DateTimeLayout),
				"CreateFromDateTime": CreateFromDateTime(2020, 8, 5, 13, 14, 15),
				"CreateFromJulian":   CreateFromJulian(Parse("2020-08-05 13:14:15").Julian().JD(9)),
			} {
				assert.NoError(t, c.Error, name)
				assert.Equal(t, want.Unix(), c.Timestamp(), name)
			}
			for name, c := range map[string]*Carbon{
				"CreateFromLunar":   CreateFromLunar(2020, 6, 16, false),
				"CreateFromPersian": CreateFromPersian(1399, 5, 15),
				"CreateFromHebrew":  CreateFromHebrew(5780, 5, 15).StartOfDay(),
			} {
				assert.NoError(t, c.Error, name)
				assert.Equal(t, midnight.Unix(), c.Timestamp(), name)
			}
		})
	}
}

func TestSetLocationCanBeReplaced(t *testing.T) {
	t.Cleanup(ResetDefault)

	for name, replace := range map[string]func(){
		"SetTimezone":     func() { SetTimezone("EST") },
		"SetDefault":      func() { SetDefault(Default{Timezone: "EST"}) },
		"SetLocation":     func() { SetLocation(time.FixedZone("EST", -5*3600)) },
		"DefaultTimezone": func() { DefaultTimezone = "Etc/GMT+5" },
	} {
		t.Run(name, func(t *testing.T) {
			ResetDefault()
			SetLocation(time.FixedZone("EST", -4*3600))
			replace()
			assert.Equal(t, -5*3600, Parse("2020-08-05 13:14:15").ZoneOffset())
		})
	}

	t.Run("ResetDefault", func(t *testing.T) {
		SetLocation(time.FixedZone("UTC", 3600))
		ResetDefault()
		assert.Equal(t, 0, Parse("2020-08-05 13:14:15").ZoneOffset())
	})

	t.Run("failed setters keep the location", func(t *testing.T) {
		ResetDefault()
		SetLocation(time.FixedZone("CST", 8*3600))
		assert.Error(t, SetTimezone("xxx").Error)
		assert.Error(t, SetLocation(nil).Error)
		assert.Equal(t, 8*3600, Parse("2020-08-05 13:14:15").ZoneOffset())
	})
}
