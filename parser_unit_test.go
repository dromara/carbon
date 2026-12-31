package carbon

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ParserSuite struct {
	suite.Suite
}

func TestParserSuite(t *testing.T) {
	suite.Run(t, new(ParserSuite))
}

func (s *ParserSuite) TestParseRelativeTimezone() {
	previous := DefaultTimezone
	DefaultTimezone = UTC
	s.T().Cleanup(func() {
		DefaultTimezone = previous
		ClearTestNow()
	})

	SetTestNow(Parse("2025-11-02 00:30:00", NewYork))
	s.Equal("2025-11-02 00:30:00", Parse("now", NewYork).ToDateTimeString())
	s.Equal("2025-11-03 00:30:00", Parse("tomorrow", NewYork).ToDateTimeString())
	s.Equal("2025-11-01 00:30:00", Parse("yesterday", NewYork).ToDateTimeString())

	SetTestNow(Parse("2025-11-03 00:30:00", NewYork))
	s.Equal("2025-11-02 00:30:00", Parse("yesterday", NewYork).ToDateTimeString())

	SetTestNow(Parse("2025-03-09 00:30:00", NewYork))
	s.Equal("2025-03-10 00:30:00", Parse("tomorrow", NewYork).ToDateTimeString())

	SetTestNow(Parse("2025-03-10 00:30:00", NewYork))
	s.Equal("2025-03-09 00:30:00", Parse("yesterday", NewYork).ToDateTimeString())
	s.True(Parse("now", "invalid timezone").HasError())
	s.True(Parse("yesterday", "invalid timezone").HasError())
	s.True(Parse("tomorrow", "invalid timezone").HasError())
}

func (s *ParserSuite) TestParse() {
	s.Run("empty value", func() {
		c := Parse("")
		s.False(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error value", func() {
		c := Parse("xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty timezone", func() {
		c := Parse("2020-08-05", "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timezone", func() {
		c := Parse("2020-08-05", "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("without timezone", func() {
		s.Equal(Now().Timestamp(), Parse("now").Timestamp())
		s.Equal(Yesterday().Timestamp(), Parse("yesterday").Timestamp())
		s.Equal(Tomorrow().Timestamp(), Parse("tomorrow").Timestamp())
		s.Equal("2020-08-05 00:00:00 +0000 UTC", Parse("2020-8-5").ToString())
		s.Equal("2020-08-05 00:00:00 +0000 UTC", Parse("2020-8-05").ToString())
		s.Equal("2020-08-05 00:00:00 +0000 UTC", Parse("2020-08-05").ToString())
		s.Equal("2020-08-05 01:02:03 +0000 UTC", Parse("2020-8-5 1:2:3").ToString())
		s.Equal("2020-08-05 01:02:03 +0000 UTC", Parse("2020-08-05 1:2:03").ToString())
		s.Equal("2020-08-05 01:02:03 +0000 UTC", Parse("2020-08-05 1:02:03").ToString())
		s.Equal("2020-08-05 01:02:03 +0000 UTC", Parse("2020-08-05 01:02:03").ToString())
		s.Equal(Parse("2022-03-08T03:01:14-07:00").ToString(), Parse("2022-03-08T10:01:14Z").ToString())
	})

	s.Run("with timezone", func() {
		s.Equal(Now().Timestamp(), Parse("now", PRC).Timestamp())
		s.Equal(Yesterday().Timestamp(), Parse("yesterday", PRC).Timestamp())
		s.Equal(Tomorrow().Timestamp(), Parse("tomorrow", PRC).Timestamp())
		s.Equal("2020-08-05 00:00:00 +0800 CST", Parse("2020-8-5", PRC).ToString())
		s.Equal("2020-08-05 00:00:00 +0800 CST", Parse("2020-8-05", PRC).ToString())
		s.Equal("2020-08-05 00:00:00 +0800 CST", Parse("2020-08-05", PRC).ToString())
		s.Equal("2020-08-05 01:02:03 +0800 CST", Parse("2020-8-5 1:2:3", PRC).ToString())
		s.Equal("2020-08-05 01:02:03 +0800 CST", Parse("2020-08-05 1:2:03", PRC).ToString())
		s.Equal("2020-08-05 01:02:03 +0800 CST", Parse("2020-08-05 1:02:03", PRC).ToString())
		s.Equal("2020-08-05 01:02:03 +0800 CST", Parse("2020-08-05 01:02:03", PRC).ToString())
		s.Equal(Parse("2022-03-08T03:01:14-07:00", PRC).ToString(), Parse("2022-03-08T10:01:14Z", PRC).ToString())
	})

	s.Run("postgres time type", func() {
		// date type
		s.Equal("2020-08-05 00:00:00 +0000 UTC", Parse("2020-08-05").ToString())

		// time
		s.Equal("0000-01-01 13:14:15 +0000 UTC", Parse("13:14:15").ToString())
		// timetz
		s.Equal("0000-01-01 05:14:15 +0000 UTC", Parse("13:14:15+08").ToString())

		// timestamp
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-08-05 13:14:15").ToString())
		// timestamptz
		s.Equal("2020-08-05 05:14:15 +0000 UTC", Parse("2020-08-05 13:14:15+08").ToString())
	})

	s.Run("sqlserver time type", func() {
		// date type
		s.Equal("2020-08-05 00:00:00 +0000 UTC", Parse("2020-08-05").ToString())

		// time type
		s.Equal("0000-01-01 13:14:15 +0000 UTC", Parse("13:14:15.0000000").ToString())
		s.Equal("0000-01-01 13:14:15.9999999 +0000 UTC", Parse("13:14:15.9999999").ToString())

		// smalldatetime type
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-08-05 13:14:15").ToString())

		// datetime type
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-08-05 13:14:15.000").ToString())
		s.Equal("2020-08-05 13:14:15.999 +0000 UTC", Parse("2020-08-05 13:14:15.999").ToString())

		// datetime2 type
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-08-05 13:14:15.0000000").ToString())
		s.Equal("2020-08-05 13:14:15.9999999 +0000 UTC", Parse("2020-08-05 13:14:15.9999999").ToString())

		// datetimeoffset type
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-08-05 13:14:15.0000000 +00:00").ToString())
		s.Equal("2020-08-05 05:14:15.9999999 +0000 UTC", Parse("2020-08-05 13:14:15.9999999 +08:00").ToString())
	})

	s.Run("diverse separators and timezone variants", func() {
		cases := [][2]string{
			{"2020-08-05 13:14:15", "2020/8/5 13:14:15"},          // slash
			{"2020-08-05 13:14:15", "2020.8.5 13:14:15"},          // dot
			{"2020-08-05 13:14:15", "2020-08-05T13:14:15"},        // with T
			{"2020-08-05T13:14:15Z", "2020-08-05T13:14:15+00:00"}, // Z vs +00:00
			{"2020-08-05T13:14:15+02:00", "2020-08-05T11:14:15Z"}, // with offset
			{"2020-08-05T13:14:15-0700", "2020-08-05T20:14:15Z"},  // numeric offset
		}
		for _, pair := range cases {
			left := Parse(pair[0])
			right := Parse(pair[1])
			s.False(left.HasError())
			s.False(right.HasError())
			s.Equal(left.Timestamp(), right.Timestamp())
		}

		withTz := [][2]string{
			{"2020-08-05 13:14:15", "2020/8/5 13:14:15"},
			{"2020-08-05T13:14:15Z", "2020-08-05T21:14:15+08:00"},
			{"2020-08-05T13:14:15+02:00", "2020-08-05T19:14:15+08:00"},
		}
		for _, pair := range withTz {
			left := Parse(pair[0], PRC)
			right := Parse(pair[1], PRC)
			s.False(left.HasError())
			s.False(right.HasError())
			s.Equal(left.Timestamp(), right.Timestamp())
		}
	})

	s.Run("24-hour clock without zero padding after T", func() {
		s.Equal("2020-08-05 01:14:15 +0000 UTC", Parse("2020-8-5T1:14:15").ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", Parse("2020-8-5T13:14:15").ToString())
		s.Equal("2020-08-05 13:14:15.999 +0000 UTC", Parse("2020-8-5T13:14:15.999").ToString())
		s.Equal("2020-08-05 20:14:15 +0000 UTC", Parse("2020-8-5T13:14:15-0700").ToString())
		s.Equal("2020-08-05 20:14:15.999 +0000 UTC", Parse("2020-8-5T13:14:15.999-0700").ToString())
		// the parsed layout is also the output layout
		s.Equal("2020-8-5T00:14:15", Parse("2020-8-5T00:14:15").String())
		s.Equal("2020-8-5T20:14:15+0000", Parse("2020-8-5T13:14:15-0700").String())
	})

	s.Run("formatted date", func() {
		c := CreateFromDateTime(2020, 8, 5, 13, 14, 15, PRC)
		s.Equal("2020-08-05 00:00:00 +0800 CST", Parse(c.ToFormattedDateString(), PRC).ToString())
		s.Equal("2020-08-05 00:00:00 +0800 CST", Parse(c.ToFormattedDayDateString(), PRC).ToString())
		s.Equal("2020-08-05 13:14:00 +0800 CST", Parse(c.ToDayDateTimeString(), PRC).ToString())

		s.Equal("2020-12-25 00:00:00 +0000 UTC", Parse("Dec 25, 2020").ToString())
		s.Equal("2020-12-25 00:00:00 +0000 UTC", Parse("Fri, Dec 25, 2020").ToString())
		// the parsed layout is also the output layout
		s.Equal("Dec 25, 2020", Parse("Dec 25, 2020").String())
		s.Equal("Fri, Dec 25, 2020", Parse("Fri, Dec 25, 2020").String())
	})

	// https://github.com/dromara/carbon/issues/202
	s.Run("issue202", func() {
		s.Equal("2023-01-08 09:02:48 +0000 UTC", Parse("2023-01-08T09:02:48").ToString())
		s.Equal("2023-01-08 09:02:48 +0000 UTC", Parse("2023-1-8T09:02:48").ToString())
		s.Equal("2023-01-08 09:02:48 +0000 UTC", Parse("2023-01-08T9:2:48").ToString())
		s.Equal("2023-01-08 09:02:48 +0000 UTC", Parse("2023-01-8T9:2:48").ToString())
	})

	s.Run("zone without a named abbreviation", func() {
		for _, tz := range []string{"Asia/Kathmandu", "Australia/Lord_Howe", "America/Sao_Paulo"} {
			c := CreateFromDateTimeNano(2020, 8, 5, 13, 14, 15, 999999999, tz)
			s.Equal(c.Timestamp(), Parse(c.ToString(), tz).Timestamp())
			s.Equal(c.TimestampNano(), Parse(c.ToString(), tz).TimestampNano())
			s.Equal(c.Timestamp(), Parse(c.ToCookieString(), tz).Timestamp())
			s.Equal(c.Timestamp(), Parse(c.ToRfc850String(), tz).Timestamp())
			s.Equal(c.Timestamp(), Parse(c.ToUnixDateString(), tz).Timestamp())
		}
		s.Equal("2020-08-05 13:14:15 +0545 +0545", Parse("2020-08-05 13:14:15 +0545 +0545", "Asia/Kathmandu").ToString())
		s.Equal("2020-08-05 07:29:15 +0000 UTC", Parse("2020-08-05 13:14:15 +0545 +0545").ToString())
		// named abbreviations still parse as before
		s.Equal("2020-08-05 13:14:15 +0800 CST", Parse("2020-08-05 13:14:15 +0800 CST", PRC).ToString())
	})
	s.Run("numeric zone offset without zone name", func() {
		s.Equal("2020-08-05 07:44:15 +0000 UTC", Parse("2020-08-05 13:14:15 +0530").ToString())
		s.Equal("2020-08-05 21:14:15 +0000 UTC", Parse("2020-08-05 13:14:15 -0800").ToString())
		s.Equal("2020-08-05 07:44:15.123456 +0000 UTC", Parse("2020-08-05 13:14:15.123456 +0530").ToString())
		s.Equal("2020-08-05 21:14:15.123456789 +0000 UTC", Parse("2020-08-05 13:14:15.123456789 -0800").ToString())
		s.Equal("2020-08-05 07:44:15 +0000 UTC", Parse("2020-08-05 13:14:15+0530").ToString())
		s.Equal("2020-08-05 16:44:15 +0900 JST", Parse("2020-08-05 13:14:15 +0530", "Asia/Tokyo").ToString())
		// the offset followed by a zone name still parses as before
		s.Equal("2020-08-05 07:44:15 +0000 UTC", Parse("2020-08-05 13:14:15 +0530 IST").ToString())
	})

	// https://github.com/dromara/carbon/issues/232
	s.Run("issue232", func() {
		s.Equal("0000-01-01 00:00:00 +0000 UTC", Parse("0000-01-01 00:00:00").ToString())
		s.Equal("0001-01-01 00:00:00 +0000 UTC", Parse("0001-01-01 00:00:00").ToString())
		s.Equal("", Parse("0001-00-00 00:00:00").ToString())
	})

	s.Run("clock change at midnight", func() {
		// clocks jumped from 00:00 to 01:00 on 2024-09-08, so midnight does not exist
		s.Equal("2024-09-08 01:00:00 -0300 -03", Parse("2024-09-08", "America/Santiago").ToString())
		s.Equal("2024-09-08 01:30:00 -0300 -03", Parse("2024-09-08 00:30:00", "America/Santiago").ToString())
		// these are exact times
		s.Equal("2024-09-07 23:30:00 -0400 -04", Parse("2024-09-07 23:30:00", "America/Santiago").ToString())
		s.Equal("2024-09-07 23:30:00 -0400 -04", Parse("2024-09-07T23:30:00-04:00", "America/Santiago").ToString())
		s.Equal("2024-03-09 23:30:00 -0500 CST", Parse("Sun, 10 Mar 2024 00:30:00 CDT", "America/Havana").ToString())
	})
}

func (s *ParserSuite) TestParseByLayout() {
	s.Run("empty value", func() {
		c := ParseByLayout("", DateFormat)
		s.False(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error value", func() {
		c := ParseByLayout("xxx", DateFormat)
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty layout", func() {
		c := ParseByLayout("2020-08-05", "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error layout", func() {
		c := ParseByLayout("2020-08-05", "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty timezone", func() {
		c := ParseByLayout("2020-08-05", DateLayout, "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timezone", func() {
		c := ParseByLayout("2020-08-05", DateLayout, "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timestamp", func() {
		s.Error(ParseByLayout("2020-08-05", TimestampLayout).Error)
		s.Error(ParseByLayout("2020-08-05", TimestampMilliLayout).Error)
		s.Error(ParseByLayout("2020-08-05", TimestampMicroLayout).Error)
		s.Error(ParseByLayout("2020-08-05", TimestampNanoLayout).Error)
	})

	s.Run("without timezone", func() {
		s.Equal("2020-08-05 00:00:00 +0000 UTC", ParseByLayout("2020-08-05", DateLayout).ToString())
		s.Equal("0000-01-01 13:14:15 +0000 UTC", ParseByLayout("13:14:15", TimeLayout).ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByLayout("2020-08-05 13:14:15", DateTimeLayout).ToString())

		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByLayout("2020|08|05 13:14:15", "2006|01|02 15:04:05").ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByLayout("It is 2020-08-05 13:14:15", "It is 2006-01-02 15:04:05").ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByLayout("今天是 2020年08月05日13时14分15秒", "今天是 2006年01月02日15时04分05秒").ToString())
	})

	s.Run("with timezone", func() {
		s.Equal("2020-08-05 00:00:00 +0800 CST", ParseByLayout("2020-08-05", DateLayout, PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByLayout("2020-08-05 13:14:15", DateTimeLayout, PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByLayout("2020-08-05 13:14:15", DateTimeLayout, PRC).ToString())

		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByFormat("It is 2020-08-05 13:14:15", "\\I\\t \\i\\s 2006-01-02 15:04:05", PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByLayout("2020|08|05 13:14:15", "2006|01|02 15:04:05", PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByLayout("今天是 2020年08月05日13时14分15秒", "今天是 2006年01月02日15时04分05秒", PRC).ToString())
	})

	s.Run("clock change at midnight", func() {
		s.Equal("2024-09-08 01:00:00 -0300 -03", ParseByLayout("2024-09-08", DateLayout, "America/Santiago").ToString())
	})
}

func (s *ParserSuite) TestParseByLayouts() {
	s.Run("empty value", func() {
		c := ParseByLayouts("", []string{DateTimeLayout})
		s.False(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error value", func() {
		c := ParseByLayouts("xxx", []string{DateTimeLayout})
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty timezone", func() {
		c := ParseByLayouts("2020-08-05 13:14:15", []string{DateLayout}, "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timezone", func() {
		c := ParseByLayouts("2020-08-05 13:14:15", []string{DateLayout}, "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty layouts", func() {
		c := ParseByLayouts("2020-08-05 13:14:15", []string{})
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("without timezone", func() {
		c := ParseByLayouts("2020|8|5 1|2|3", []string{"2006|01|02 15|04|05", "2006|1|2 3|4|5"})
		s.Equal("2020-08-05 01:02:03 +0000 UTC", c.ToString())
		s.Equal("2006|1|2 3|4|5", c.CurrentLayout())
	})

	s.Run("with timezone", func() {
		c := ParseByLayouts("2020|8|5 1|2|3", []string{"2006|01|02 15|04|05", "2006|1|2 3|4|5"}, PRC)
		s.Equal("2020-08-05 01:02:03 +0800 CST", c.ToString())
		s.Equal("2006|1|2 3|4|5", c.CurrentLayout())
	})

	s.Run("clock change at midnight", func() {
		s.Equal("2024-09-08 01:00:00 -0300 -03", ParseByLayouts("2024-09-08", []string{DateLayout}, "America/Santiago").ToString())
	})
}

func (s *ParserSuite) TestParseByFormat() {
	s.Run("empty value", func() {
		c := ParseByFormat("", DateFormat)
		s.False(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error value", func() {
		c := ParseByFormat("xxx", DateFormat)
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty format", func() {
		c := ParseByFormat("2020-08-05", "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error format", func() {
		c := ParseByFormat("2020-08-05", "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty timezone", func() {
		c := ParseByFormat("2020-08-05", DateFormat, "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timezone", func() {
		c := ParseByFormat("2020-08-05", DateFormat, "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timestamp", func() {
		s.Error(ParseByFormat("2020-08-05", TimestampFormat).Error)
		s.Error(ParseByFormat("2020-08-05", TimestampMilliFormat).Error)
		s.Error(ParseByFormat("2020-08-05", TimestampMicroFormat).Error)
		s.Error(ParseByFormat("2020-08-05", TimestampNanoFormat).Error)
	})

	s.Run("without timezone", func() {
		s.Equal("2020-08-05 00:00:00 +0000 UTC", ParseByFormat("2020-08-05", DateFormat).ToString())
		s.Equal("0000-01-01 13:14:15 +0000 UTC", ParseByFormat("13:14:15", TimeFormat).ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByFormat("2020-08-05 13:14:15", DateTimeFormat).ToString())

		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByFormat("2020|08|05 13:14:15", "Y|m|d H:i:s").ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByFormat("It is 2020-08-05 13:14:15", "\\I\\t \\i\\s Y-m-d H:i:s").ToString())
		s.Equal("2020-08-05 13:14:15 +0000 UTC", ParseByFormat("今天是 2020年08月05日13时14分15秒", "今天是 Y年m月d日H时i分s秒").ToString())
	})

	s.Run("with timezone", func() {
		s.Equal("2020-08-05 00:00:00 +0800 CST", ParseByFormat("2020-08-05", DateFormat, PRC).ToString())
		s.Equal("0000-01-01 13:14:15 +0805 LMT", ParseByFormat("13:14:15", TimeFormat, PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByFormat("2020-08-05 13:14:15", DateTimeFormat, PRC).ToString())

		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByFormat("2020|08|05 13:14:15", "Y|m|d H:i:s", PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByFormat("It is 2020-08-05 13:14:15", "\\I\\t \\i\\s Y-m-d H:i:s", PRC).ToString())
		s.Equal("2020-08-05 13:14:15 +0800 CST", ParseByFormat("今天是 2020年08月05日13时14分15秒", "今天是 Y年m月d日H时i分s秒", PRC).ToString())
	})

	s.Run("clock change at midnight", func() {
		s.Equal("2024-09-08 01:00:00 -0300 -03", ParseByFormat("2024-09-08", DateFormat, "America/Santiago").ToString())
	})
}

func (s *ParserSuite) TestParseByFormats() {
	s.Run("empty value", func() {
		c := ParseByFormats("", []string{DateTimeLayout})
		s.False(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error value", func() {
		c := ParseByFormats("xxx", []string{DateTimeLayout})
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty timezone", func() {
		c := ParseByFormats("2020-08-05 13:14:15", []string{DateFormat}, "")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("error timezone", func() {
		c := ParseByFormats("2020-08-05 13:14:15", []string{DateFormat, DateTimeLayout}, "xxx")
		s.True(c.HasError())
		s.Empty(c.String())
	})

	s.Run("empty formats", func() {
		c := ParseByFormats("2020-08-05 13:14:15", []string{})
		s.True(c.HasError())
		s.Empty(c.ToString())
	})

	s.Run("without timezone", func() {
		c := ParseByFormats("2020|8|5 01|02|03", []string{"Y|m|d H|i|s", "Y|n|j h|i|s"})
		s.Equal("2020-08-05 01:02:03 +0000 UTC", c.ToString())
		s.Equal("2006|1|2 03|04|05", c.CurrentLayout())
	})

	s.Run("with timezone", func() {
		c := ParseByFormats("2020|8|5 01|02|03", []string{"Y|m|d H|i|s", "Y|n|j h|i|s"}, PRC)
		s.Equal("2020-08-05 01:02:03 +0800 CST", c.ToString())
		s.Equal("2006|1|2 03|04|05", c.CurrentLayout())
	})

	s.Run("clock change at midnight", func() {
		s.Equal("2024-09-08 01:00:00 -0300 -03", ParseByFormats("2024-09-08", []string{DateFormat}, "America/Santiago").ToString())
	})
}

func (s *ParserSuite) TestParseTimestampLayout() {
	c := Parse("2025-03-08T12:34:56.123+05:30", UTC)
	s.NoError(c.Error)
	s.Equal(RFC3339Layout, c.currentLayout)
	s.Equal("2025-03-08 07:04:56.123", c.ToDateTimeMilliString())

	// A compact offset still goes through the other default layouts.
	c = Parse("2025-03-08T12:34:56+0530", UTC)
	s.NoError(c.Error)
	s.Equal("2006-01-02T15:04:05-0700", c.currentLayout)
	s.Equal("2025-03-08 07:04:56", c.ToDateTimeString())
}
