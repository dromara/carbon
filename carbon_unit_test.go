package carbon

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type CarbonSuite struct {
	suite.Suite
}

func TestCarbonSuite(t *testing.T) {
	suite.Run(t, new(CarbonSuite))
}

func (s *CarbonSuite) TestNewCarbon() {
	loc, _ := time.LoadLocation(PRC)

	t1, _ := time.Parse(DateTimeLayout, "2020-08-05 13:14:15")
	t2, _ := time.ParseInLocation(DateTimeLayout, "2020-08-05 13:14:15", loc)

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.False(c.HasError())
		s.True(c.IsZero())
	})

	s.Run("valid carbon", func() {
		s.Equal("2020-08-05 13:14:15 +0000 UTC", NewCarbon(t1).ToString())
		s.Equal(t1.String(), NewCarbon(t1).ToString())

		s.Equal("2020-08-05 13:14:15 +0800 CST", NewCarbon(t2).ToString())
		s.Equal(t2.String(), NewCarbon(t2).ToString())
	})
}

// A Carbon field that was never set is a zero Carbon{}, which has no location.
func (s *CarbonSuite) TestCarbon_ZeroValue() {
	s.Run("missing json field", func() {
		var user struct {
			Birthday Carbon `json:"birthday"`
		}
		s.NoError(json.Unmarshal([]byte(`{}`), &user))
		s.True(user.Birthday.IsValid())
		s.Equal("0001-01-01 00:00:00 +0000 UTC", user.Birthday.StartOfDay().ToString())
	})

	s.Run("getter", func() {
		s.Equal(31, new(Carbon).DaysInMonth())
		s.Equal(1, new(Carbon).WeekOfMonth())
		s.False(new(Carbon).IsLongYear())
	})

	s.Run("same as zero time", func() {
		for name, call := range map[string]func(*Carbon) *Carbon{
			"StartOfDay":         (*Carbon).StartOfDay,
			"EndOfDay":           (*Carbon).EndOfDay,
			"StartOfHour":        (*Carbon).StartOfHour,
			"EndOfHour":          (*Carbon).EndOfHour,
			"EndOfMonth":         (*Carbon).EndOfMonth,
			"StartOfYear":        (*Carbon).StartOfYear,
			"AddYearNoOverflow":  (*Carbon).AddYearNoOverflow,
			"SubMonthNoOverflow": (*Carbon).SubMonthNoOverflow,

			"SetDateTime":      func(c *Carbon) *Carbon { return c.SetDateTime(2020, 8, 5, 13, 14, 15) },
			"SetDateTimeMilli": func(c *Carbon) *Carbon { return c.SetDateTimeMilli(2020, 8, 5, 13, 14, 15, 999) },
			"SetDateTimeMicro": func(c *Carbon) *Carbon { return c.SetDateTimeMicro(2020, 8, 5, 13, 14, 15, 999) },
			"SetDateTimeNano":  func(c *Carbon) *Carbon { return c.SetDateTimeNano(2020, 8, 5, 13, 14, 15, 999) },
			"SetDate":          func(c *Carbon) *Carbon { return c.SetDate(2020, 8, 5) },
			"SetDateMilli":     func(c *Carbon) *Carbon { return c.SetDateMilli(2020, 8, 5, 999) },
			"SetDateMicro":     func(c *Carbon) *Carbon { return c.SetDateMicro(2020, 8, 5, 999) },
			"SetDateNano":      func(c *Carbon) *Carbon { return c.SetDateNano(2020, 8, 5, 999) },
			"SetTime":          func(c *Carbon) *Carbon { return c.SetTime(13, 14, 15) },
			"SetTimeMilli":     func(c *Carbon) *Carbon { return c.SetTimeMilli(13, 14, 15, 999) },
			"SetTimeMicro":     func(c *Carbon) *Carbon { return c.SetTimeMicro(13, 14, 15, 999) },
			"SetTimeNano":      func(c *Carbon) *Carbon { return c.SetTimeNano(13, 14, 15, 999) },
			"SetYear":          func(c *Carbon) *Carbon { return c.SetYear(2020) },
			"SetMonth":         func(c *Carbon) *Carbon { return c.SetMonth(8) },
			"SetDay":           func(c *Carbon) *Carbon { return c.SetDay(5) },
			"SetHour":          func(c *Carbon) *Carbon { return c.SetHour(13) },
			"SetMinute":        func(c *Carbon) *Carbon { return c.SetMinute(14) },
			"SetSecond":        func(c *Carbon) *Carbon { return c.SetSecond(15) },
			"SetMillisecond":   func(c *Carbon) *Carbon { return c.SetMillisecond(999) },
			"SetMicrosecond":   func(c *Carbon) *Carbon { return c.SetMicrosecond(999) },
			"SetNanosecond":    func(c *Carbon) *Carbon { return c.SetNanosecond(999) },
		} {
			s.Equal(call(NewCarbon(StdTime{})).ToString(), call(new(Carbon)).ToString(), name)
		}
	})
}

func (s *CarbonSuite) TestCarbon_Copy() {
	s.Run("copy nil", func() {
		var oldCarbon *Carbon
		oldCarbon = nil
		newCarbon := oldCarbon.Copy()

		s.Nil(oldCarbon)
		s.Nil(newCarbon)

		oldCarbon = oldCarbon.AddDay()
		s.Nil(oldCarbon)
		s.Nil(newCarbon)
	})

	s.Run("copy time", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		s.Equal("2020-08-05 00:00:00 +0000 UTC", oldCarbon.ToString())
		s.Equal("2020-08-05 00:00:00 +0000 UTC", newCarbon.ToString())

		oldCarbon = oldCarbon.AddDay()
		s.Equal("2020-08-06 00:00:00 +0000 UTC", oldCarbon.ToString())
		s.Equal("2020-08-05 00:00:00 +0000 UTC", newCarbon.ToString())
	})

	s.Run("copy timezone", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		s.Equal(UTC, oldCarbon.Timezone())
		s.Equal(UTC, newCarbon.Timezone())

		oldCarbon = oldCarbon.SetTimezone(PRC)
		s.Equal(PRC, oldCarbon.Timezone())
		s.Equal(UTC, newCarbon.Timezone())

		newCarbon = newCarbon.SetTimezone(Japan)
		s.Equal(PRC, oldCarbon.Timezone())
		s.Equal(Japan, newCarbon.Timezone())
	})

	s.Run("copy layout", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		s.Equal("2006-01-02", oldCarbon.CurrentLayout())
		s.Equal("2006-01-02", newCarbon.CurrentLayout())

		oldCarbon = oldCarbon.SetLayout(DateTimeLayout)
		s.Equal(DateTimeLayout, oldCarbon.CurrentLayout())
		s.Equal(DateLayout, newCarbon.CurrentLayout())

		newCarbon = newCarbon.SetLayout(RFC1036Layout)
		s.Equal(DateTimeLayout, oldCarbon.CurrentLayout())
		s.Equal(RFC1036Layout, newCarbon.CurrentLayout())
	})

	s.Run("copy weekStartsAt", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		s.Equal(DefaultWeekStartsAt, oldCarbon.WeekStartsAt())
		s.Equal(DefaultWeekStartsAt, newCarbon.WeekStartsAt())

		oldCarbon = oldCarbon.SetWeekStartsAt(Monday)
		s.Equal(Monday, oldCarbon.WeekStartsAt())
		s.Equal(DefaultWeekStartsAt, newCarbon.WeekStartsAt())

		newCarbon = newCarbon.SetWeekStartsAt(Sunday)
		s.Equal(Monday, oldCarbon.WeekStartsAt())
		s.Equal(Sunday, newCarbon.WeekStartsAt())
	})

	s.Run("copy lang", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		s.Equal("August", oldCarbon.ToMonthString())
		s.Equal("August", newCarbon.ToMonthString())

		oldCarbon.SetLocale("zh-CN")
		s.False(newCarbon.HasError())
		s.False(oldCarbon.HasError())
		s.Equal("八月", oldCarbon.ToMonthString())
		s.Equal("August", newCarbon.ToMonthString())

		newCarbon.SetLocale("ja")
		s.False(newCarbon.HasError())
		s.False(oldCarbon.HasError())
		s.Equal("八月", oldCarbon.ToMonthString())
		s.Equal("8月", newCarbon.ToMonthString())
	})

	// https://github.com/dromara/carbon/issues/353
	s.Run("copy lang customization", func() {
		oldCarbon := Parse("2020-08-05")
		newCarbon := oldCarbon.Copy()

		lang := NewLanguage()
		lang.SetLocale("en")
		lang.SetResources(map[string]string{
			"months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})
		newCarbon = newCarbon.SetLanguage(lang)

		s.Equal("Ⅷ", newCarbon.ToMonthString())
		s.Equal("August", oldCarbon.ToMonthString())
	})

	s.Run("copy error", func() {
		oldCarbon := Parse("xxx")
		newCarbon := oldCarbon.Copy()

		s.True(oldCarbon.HasError())
		s.True(newCarbon.HasError())

		newCarbon = newCarbon.SetLayout("xxx")
		s.True(oldCarbon.HasError())
		s.True(newCarbon.HasError())
	})
}

func (s *CarbonSuite) TestSleep() {
	s.Run("sleep in normal mode", func() {
		ClearTestNow()
		s.False(IsTestNow())

		start := time.Now()

		Sleep(1 * time.Millisecond)

		duration := time.Since(start)
		s.GreaterOrEqual(duration, 1*time.Millisecond)
	})

	s.Run("sleep in test mode", func() {
		testNow := Parse("2020-08-05 13:14:15")
		SetTestNow(testNow)
		defer ClearTestNow()

		s.True(IsTestNow())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())

		Sleep(1 * time.Hour)

		s.Equal("2020-08-05 14:14:15 +0000 UTC", Now().ToString())
	})

	s.Run("sleep zero duration", func() {
		testNow := Parse("2020-08-05 13:14:15")
		SetTestNow(testNow)
		defer ClearTestNow()

		s.True(IsTestNow())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())

		Sleep(0)

		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())
	})

	s.Run("sleep negative duration", func() {
		testNow := Parse("2020-08-05 13:14:15")
		SetTestNow(testNow)
		defer ClearTestNow()

		s.True(IsTestNow())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())

		Sleep(-1 * time.Hour)

		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())
	})

	s.Run("sleep multiple times", func() {
		testNow := Parse("2020-08-05 13:14:15")
		SetTestNow(testNow)
		defer ClearTestNow()

		s.True(IsTestNow())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Now().ToString())

		Sleep(30 * time.Minute)
		s.Equal("2020-08-05 13:44:15 +0000 UTC", Now().ToString())

		Sleep(15 * time.Minute)
		s.Equal("2020-08-05 13:59:15 +0000 UTC", Now().ToString())

		Sleep(45 * time.Second)
		s.Equal("2020-08-05 14:00:00 +0000 UTC", Now().ToString())
	})
}
