package carbon

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type DifferenceSuite struct {
	suite.Suite
}

func TestDifferenceSuite(t *testing.T) {
	suite.Run(t, new(DifferenceSuite))
}

func (s *DifferenceSuite) SetupTest() {
	SetTestNow(Parse("2020-08-05 13:14:15"))
}

func (s *DifferenceSuite) TearDownTest() {
	ClearTestNow()
}

func (s *DifferenceSuite) TestCarbon_DiffInYears() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInYears())
		s.Zero(Now().DiffInYears(c))
		s.Zero(c.DiffInYears(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(2019), c.DiffInYears())
		s.Equal(int64(-2019), Now().DiffInYears(c))
		s.Equal(int64(0), c.DiffInYears(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInYears())
		s.Zero(Now().DiffInYears(c))
		s.Zero(c.DiffInYears(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInYears())
		s.Zero(Now().DiffInYears(c))
		s.Zero(c.DiffInYears(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInYears())
		s.Equal(int64(0), Parse("2021-01-01 13:14:15").DiffInYears())
		s.Equal(int64(-1), Parse("2021-08-28 13:14:59").DiffInYears())
		s.Equal(int64(1), Parse("2018-08-28 13:14:59").DiffInYears())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInYears(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-12-31 13:14:15").DiffInYears(Parse("2021-01-01 13:14:15")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInYears(Parse("2021-08-28 13:14:59")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:15").DiffInYears(Parse("2018-08-28 13:14:59")))
	})

	s.Run("across timezones", func() {
		// 2023-12-31 20:00:00 in New York is 2024-01-01 01:00:00 in UTC
		s.Equal(int64(1), Parse("2023-01-01 00:00:00", UTC).DiffInYears(Parse("2023-12-31 20:00:00", NewYork)))
		s.Equal(int64(-1), Parse("2023-12-31 20:00:00", NewYork).DiffInYears(Parse("2023-01-01 00:00:00", UTC)))
		// 2025-01-01 05:00:00 in Tokyo is 2024-12-31 20:00:00 in UTC
		s.Equal(int64(0), Parse("2023-12-31 22:00:00", UTC).DiffInYears(Parse("2025-01-01 05:00:00", Tokyo)))
		s.Equal(int64(0), Parse("2025-01-01 05:00:00", Tokyo).DiffInYears(Parse("2023-12-31 22:00:00", UTC)))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInYears() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInYears())
		s.Zero(Now().DiffAbsInYears(c))
		s.Zero(c.DiffAbsInYears(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(2019), c.DiffAbsInYears())
		s.Equal(int64(2019), Now().DiffAbsInYears(c))
		s.Equal(int64(0), c.DiffAbsInYears(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInYears())
		s.Zero(Now().DiffAbsInYears(c))
		s.Zero(c.DiffAbsInYears(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInYears())
		s.Zero(Now().DiffAbsInYears(c))
		s.Zero(c.DiffAbsInYears(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInYears())
		s.Equal(int64(0), Parse("2021-01-01 13:14:15").DiffAbsInYears())
		s.Equal(int64(1), Parse("2021-08-28 13:14:59").DiffAbsInYears())
		s.Equal(int64(1), Parse("2018-08-28 13:14:59").DiffAbsInYears())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInYears(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-12-31 13:14:15").DiffAbsInYears(Parse("2021-01-01 13:14:15")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInYears(Parse("2021-08-28 13:14:59")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInYears(Parse("2018-08-28 13:14:59")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInMonths() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInMonths())
		s.Zero(Now().DiffInMonths(c))
		s.Zero(c.DiffInMonths(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(24235), c.DiffInMonths())
		s.Equal(int64(-24235), Now().DiffInMonths(c))
		s.Equal(int64(0), c.DiffInMonths(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInMonths())
		s.Zero(Now().DiffInMonths(c))
		s.Zero(c.DiffInMonths(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInMonths())
		s.Zero(Now().DiffInMonths(c))
		s.Zero(c.DiffInMonths(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMonths())
		s.Equal(int64(0), Parse("2020-07-28 13:14:00").DiffInMonths())
		s.Equal(int64(-1), Parse("2020-09-06 13:14:59").DiffInMonths())
		s.Equal(int64(23), Parse("2018-08-28 13:14:59").DiffInMonths())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMonths(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMonths(Parse("2020-07-28 13:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInMonths(Parse("2020-09-06 13:14:59")))
		s.Equal(int64(-23), Parse("2020-08-05 13:14:15").DiffInMonths(Parse("2018-08-28 13:14:59")))
	})

	s.Run("across timezones", func() {
		// 2024-02-29 20:00:00 in New York is 2024-03-01 01:00:00 in UTC
		s.Equal(int64(1), Parse("2024-02-01 00:00:00", UTC).DiffInMonths(Parse("2024-02-29 20:00:00", NewYork)))
		s.Equal(int64(-1), Parse("2024-02-29 20:00:00", NewYork).DiffInMonths(Parse("2024-02-01 00:00:00", UTC)))
		// 2024-03-01 05:00:00 in Tokyo is 2024-02-29 20:00:00 in UTC
		s.Equal(int64(0), Parse("2024-01-31 20:00:00", UTC).DiffInMonths(Parse("2024-03-01 05:00:00", Tokyo)))
		s.Equal(int64(0), Parse("2024-03-01 05:00:00", Tokyo).DiffInMonths(Parse("2024-01-31 20:00:00", UTC)))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInMonths() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInMonths())
		s.Zero(Now().DiffAbsInMonths(c))
		s.Zero(c.DiffAbsInMonths(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(24235), c.DiffAbsInMonths())
		s.Equal(int64(24235), Now().DiffAbsInMonths(c))
		s.Equal(int64(0), c.DiffAbsInMonths(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInMonths())
		s.Zero(Now().DiffAbsInMonths(c))
		s.Zero(c.DiffAbsInMonths(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInMonths())
		s.Zero(Now().DiffAbsInMonths(c))
		s.Zero(c.DiffAbsInMonths(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMonths())
		s.Equal(int64(0), Parse("2020-07-28 13:14:00").DiffAbsInMonths())
		s.Equal(int64(1), Parse("2020-09-06 13:14:59").DiffAbsInMonths())
		s.Equal(int64(23), Parse("2018-08-28 13:14:59").DiffAbsInMonths())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMonths(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMonths(Parse("2020-07-28 13:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInMonths(Parse("2020-09-06 13:14:59")))
		s.Equal(int64(23), Parse("2020-08-05 13:14:15").DiffAbsInMonths(Parse("2018-08-28 13:14:59")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInWeeks() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInWeeks())
		s.Zero(Now().DiffInWeeks(c))
		s.Zero(c.DiffInWeeks(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(105377), c.DiffInWeeks())
		s.Equal(int64(-105377), Now().DiffInWeeks(c))
		s.Equal(int64(0), c.DiffInWeeks(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInWeeks())
		s.Zero(Now().DiffInWeeks(c))
		s.Zero(c.DiffInWeeks(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInWeeks())
		s.Zero(Now().DiffInWeeks(c))
		s.Zero(c.DiffInWeeks(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInWeeks())
		s.Equal(int64(1), Parse("2020-07-28 13:14:00").DiffInWeeks())
		s.Equal(int64(-1), Parse("2020-08-12 13:14:15").DiffInWeeks())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInWeeks(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:15").DiffInWeeks(Parse("2020-07-28 13:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInWeeks(Parse("2020-08-12 13:14:15")))
	})

	s.Run("across dst", func() {
		s.Equal(int64(1), Parse("2024-03-04", NewYork).DiffInWeeks(Parse("2024-03-11", NewYork)))
		s.Equal(int64(-1), Parse("2024-03-11", NewYork).DiffInWeeks(Parse("2024-03-04", NewYork)))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInWeeks() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInWeeks())
		s.Zero(Now().DiffAbsInWeeks(c))
		s.Zero(c.DiffAbsInWeeks(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(105377), c.DiffAbsInWeeks())
		s.Equal(int64(105377), Now().DiffAbsInWeeks(c))
		s.Equal(int64(0), c.DiffAbsInWeeks(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInWeeks())
		s.Zero(Now().DiffAbsInWeeks(c))
		s.Zero(c.DiffAbsInWeeks(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInWeeks())
		s.Zero(Now().DiffAbsInWeeks(c))
		s.Zero(c.DiffAbsInWeeks(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInWeeks())
		s.Equal(int64(1), Parse("2020-07-28 13:14:00").DiffAbsInWeeks())
		s.Equal(int64(1), Parse("2020-08-12 13:14:15").DiffAbsInWeeks())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInWeeks(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInWeeks(Parse("2020-07-28 13:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInWeeks(Parse("2020-08-12 13:14:15")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInDays() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInDays())
		s.Zero(Now().DiffInDays(c))
		s.Zero(c.DiffInDays(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(737641), c.DiffInDays())
		s.Equal(int64(-737641), Now().DiffInDays(c))
		s.Equal(int64(0), c.DiffInDays(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInDays())
		s.Zero(Now().DiffInDays(c))
		s.Zero(c.DiffInDays(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInDays())
		s.Zero(Now().DiffInDays(c))
		s.Zero(c.DiffInDays(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInDays())
		s.Equal(int64(0), Parse("2020-08-04 13:14:59").DiffInDays())
		s.Equal(int64(-1), Parse("2020-08-06 13:14:15").DiffInDays())
		s.Equal(int64(1), Parse("2020-08-04 13:00:00").DiffInDays())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInDays(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInDays(Parse("2020-08-04 13:14:59")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInDays(Parse("2020-08-06 13:14:15")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:15").DiffInDays(Parse("2020-08-04 13:00:00")))
	})

	s.Run("across dst", func() {
		s.Equal(int64(1), Parse("2024-03-10", NewYork).DiffInDays(Parse("2024-03-11", NewYork)))
		s.Equal(int64(-1), Parse("2024-03-11", NewYork).DiffInDays(Parse("2024-03-10", NewYork)))
		s.Equal(int64(0), Parse("2024-11-03", NewYork).DiffInDays(Parse("2024-11-03 23:59:59", NewYork)))
		s.Equal(int64(1), Parse("2024-11-03", NewYork).DiffInDays(Parse("2024-11-04", NewYork)))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInDays() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInDays())
		s.Zero(Now().DiffAbsInDays(c))
		s.Zero(c.DiffAbsInDays(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(737641), c.DiffAbsInDays())
		s.Equal(int64(737641), Now().DiffAbsInDays(c))
		s.Equal(int64(0), c.DiffAbsInDays(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInDays())
		s.Zero(Now().DiffAbsInDays(c))
		s.Zero(c.DiffAbsInDays(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInDays())
		s.Zero(Now().DiffAbsInDays(c))
		s.Zero(c.DiffAbsInDays(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInDays())
		s.Equal(int64(0), Parse("2020-08-04 13:14:59").DiffAbsInDays())
		s.Equal(int64(1), Parse("2020-08-06 13:14:15").DiffAbsInDays())
		s.Equal(int64(1), Parse("2020-08-04 13:00:00").DiffAbsInDays())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInDays(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInDays(Parse("2020-08-04 13:14:59")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInDays(Parse("2020-08-06 13:14:15")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInDays(Parse("2020-08-04 13:00:00")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInHours() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInHours())
		s.Zero(Now().DiffInHours(c))
		s.Zero(c.DiffInHours(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(17703397), c.DiffInHours())
		s.Equal(int64(-17703397), Now().DiffInHours(c))
		s.Equal(int64(0), c.DiffInHours(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInHours())
		s.Zero(Now().DiffInHours(c))
		s.Zero(c.DiffInHours(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInHours())
		s.Zero(Now().DiffInHours(c))
		s.Zero(c.DiffInHours(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInHours())
		s.Equal(int64(0), Parse("2020-08-05 14:13:15").DiffInHours())
		s.Equal(int64(1), Parse("2020-08-05 12:14:00").DiffInHours())
		s.Equal(int64(-1), Parse("2020-08-05 14:14:15").DiffInHours())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInHours(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInHours(Parse("2020-08-05 14:13:15")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:15").DiffInHours(Parse("2020-08-05 12:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInHours(Parse("2020-08-05 14:14:15")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInHours() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInHours())
		s.Zero(Now().DiffAbsInHours(c))
		s.Zero(c.DiffAbsInHours(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(17703397), c.DiffAbsInHours())
		s.Equal(int64(17703397), Now().DiffAbsInHours(c))
		s.Equal(int64(0), c.DiffAbsInHours(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInHours())
		s.Zero(Now().DiffAbsInHours(c))
		s.Zero(c.DiffAbsInHours(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInHours())
		s.Zero(Now().DiffAbsInHours(c))
		s.Zero(c.DiffAbsInHours(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInHours())
		s.Equal(int64(0), Parse("2020-08-05 14:13:15").DiffAbsInHours())
		s.Equal(int64(1), Parse("2020-08-05 12:14:00").DiffAbsInHours())
		s.Equal(int64(1), Parse("2020-08-05 14:14:15").DiffAbsInHours())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInHours(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInHours(Parse("2020-08-05 14:13:15")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInHours(Parse("2020-08-05 12:14:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInHours(Parse("2020-08-05 14:14:15")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInMinutes() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInHours())
		s.Zero(Now().DiffAbsInHours(c))
		s.Zero(c.DiffAbsInHours(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(1062203834), c.DiffInMinutes())
		s.Equal(int64(-1062203834), Now().DiffInMinutes(c))
		s.Equal(int64(0), c.DiffInMinutes(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInMinutes())
		s.Zero(Now().DiffInMinutes(c))
		s.Zero(c.DiffInMinutes(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInMinutes())
		s.Zero(Now().DiffInMinutes(c))
		s.Zero(c.DiffInMinutes(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMinutes())
		s.Equal(int64(0), Parse("2020-08-05 13:15:10").DiffInMinutes())
		s.Equal(int64(1), Parse("2020-08-05 13:13:00").DiffInMinutes())
		s.Equal(int64(-1), Parse("2020-08-05 13:15:15").DiffInMinutes())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMinutes(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInMinutes(Parse("2020-08-05 13:15:10")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:15").DiffInMinutes(Parse("2020-08-05 13:13:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffInMinutes(Parse("2020-08-05 13:15:15")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInMinutes() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInMinutes())
		s.Zero(Now().DiffAbsInMinutes(c))
		s.Zero(c.DiffAbsInMinutes(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(1062203834), c.DiffAbsInMinutes())
		s.Equal(int64(1062203834), Now().DiffAbsInMinutes(c))
		s.Equal(int64(0), c.DiffAbsInMinutes(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInMinutes())
		s.Zero(Now().DiffAbsInMinutes(c))
		s.Zero(c.DiffAbsInMinutes(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInMinutes())
		s.Zero(Now().DiffAbsInMinutes(c))
		s.Zero(c.DiffAbsInMinutes(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMinutes())
		s.Equal(int64(0), Parse("2020-08-05 13:15:10").DiffAbsInMinutes())
		s.Equal(int64(1), Parse("2020-08-05 13:13:00").DiffAbsInMinutes())
		s.Equal(int64(1), Parse("2020-08-05 13:15:15").DiffAbsInMinutes())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMinutes(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInMinutes(Parse("2020-08-05 13:15:10")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInMinutes(Parse("2020-08-05 13:13:00")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15").DiffAbsInMinutes(Parse("2020-08-05 13:15:15")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInSeconds() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInSeconds())
		s.Zero(Now().DiffInSeconds(c))
		s.Zero(c.DiffInSeconds(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(63732230055), c.DiffInSeconds())
		s.Equal(int64(-63732230055), Now().DiffInSeconds(c))
		s.Equal(int64(0), c.DiffInSeconds(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInSeconds())
		s.Zero(Now().DiffInSeconds(c))
		s.Zero(c.DiffInSeconds(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInSeconds())
		s.Zero(Now().DiffInSeconds(c))
		s.Zero(c.DiffInSeconds(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInSeconds())
		s.Equal(int64(0), Parse("2020-08-05 13:14:15.999999").DiffInSeconds())
		s.Equal(int64(-5), Parse("2020-08-05 13:14:20").DiffInSeconds())
		s.Equal(int64(5), Parse("2020-08-05 13:14:10").DiffInSeconds())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInSeconds(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffInSeconds(Parse("2020-08-05 13:14:15.999999")))
		s.Equal(int64(5), Parse("2020-08-05 13:14:15").DiffInSeconds(Parse("2020-08-05 13:14:20")))
		s.Equal(int64(-5), Parse("2020-08-05 13:14:15").DiffInSeconds(Parse("2020-08-05 13:14:10")))
	})

	s.Run("sub second", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15.9").DiffInSeconds(Parse("2020-08-05 13:14:16.1")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:16.1").DiffInSeconds(Parse("2020-08-05 13:14:15.9")))
		s.Equal(int64(1), Parse("2020-08-05 13:14:15.5").DiffInSeconds(Parse("2020-08-05 13:14:16.5")))
		s.Equal(int64(-1), Parse("2020-08-05 13:14:16.5").DiffInSeconds(Parse("2020-08-05 13:14:15.5")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15.5").DiffInMinutes(Parse("2020-08-05 13:15:15.2")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInSeconds() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInSeconds())
		s.Zero(Now().DiffAbsInSeconds(c))
		s.Zero(c.DiffAbsInSeconds(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(63732230055), c.DiffAbsInSeconds())
		s.Equal(int64(63732230055), Now().DiffAbsInSeconds(c))
		s.Equal(int64(0), c.DiffAbsInSeconds(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInSeconds())
		s.Zero(Now().DiffAbsInSeconds(c))
		s.Zero(c.DiffAbsInSeconds(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInSeconds())
		s.Zero(Now().DiffAbsInSeconds(c))
		s.Zero(c.DiffAbsInSeconds(c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInSeconds())
		s.Equal(int64(0), Parse("2020-08-05 13:14:15.999999").DiffAbsInSeconds())
		s.Equal(int64(5), Parse("2020-08-05 13:14:20").DiffAbsInSeconds())
		s.Equal(int64(5), Parse("2020-08-05 13:14:10").DiffAbsInSeconds())

		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInSeconds(Parse("2020-08-05 13:14:15")))
		s.Equal(int64(0), Parse("2020-08-05 13:14:15").DiffAbsInSeconds(Parse("2020-08-05 13:14:15.999999")))
		s.Equal(int64(5), Parse("2020-08-05 13:14:15").DiffAbsInSeconds(Parse("2020-08-05 13:14:20")))
		s.Equal(int64(5), Parse("2020-08-05 13:14:15").DiffAbsInSeconds(Parse("2020-08-05 13:14:10")))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInString() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInString())
		s.Zero(Now().DiffInString(c))
		s.Zero(c.DiffInString(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal("2019 years", c.DiffInString())
		s.Equal("-2019 years", Now().DiffInString(c))
		s.Equal("just now", c.DiffInString(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInString())
		s.Zero(Now().DiffInString(c))
		s.Zero(c.DiffInString(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInString())
		s.Zero(Now().DiffInString(c))
		s.Zero(c.DiffInString(c))
	})

	s.Run("valid carbon", func() {
		s.Equal("just now", Now().DiffInString())
		s.Equal("-1 year", Now().AddYearsNoOverflow(1).DiffInString())
		s.Equal("1 year", Now().SubYearsNoOverflow(1).DiffInString())
		s.Equal("-1 month", Now().AddMonthsNoOverflow(1).DiffInString())
		s.Equal("1 month", Now().SubMonthsNoOverflow(1).DiffInString())
		s.Equal("-1 week", Now().AddWeeks(1).DiffInString())
		s.Equal("1 week", Now().SubWeeks(1).DiffInString())
		s.Equal("-1 day", Now().AddDays(1).DiffInString())
		s.Equal("1 day", Now().SubDays(1).DiffInString())
		s.Equal("-1 hour", Now().AddHours(1).DiffInString())
		s.Equal("1 hour", Now().SubHours(1).DiffInString())
		s.Equal("-1 minute", Now().AddMinutes(1).DiffInString())
		s.Equal("1 minute", Now().SubMinutes(1).DiffInString())
		s.Equal("-1 second", Now().AddSeconds(1).DiffInString())
		s.Equal("1 second", Now().SubSeconds(1).DiffInString())

		s.Equal("just now", Now().DiffInString(Now()))
		s.Equal("-1 year", Now().AddYearsNoOverflow(1).DiffInString(Now()))
		s.Equal("1 year", Now().SubYearsNoOverflow(1).DiffInString(Now()))
		s.Equal("-1 month", Now().AddMonthsNoOverflow(1).DiffInString(Now()))
		s.Equal("1 month", Now().SubMonthsNoOverflow(1).DiffInString(Now()))
		s.Equal("-1 week", Now().AddWeeks(1).DiffInString(Now()))
		s.Equal("1 week", Now().SubWeeks(1).DiffInString(Now()))
		s.Equal("-1 day", Now().AddDays(1).DiffInString(Now()))
		s.Equal("1 day", Now().SubDays(1).DiffInString(Now()))
		s.Equal("-1 hour", Now().AddHours(1).DiffInString(Now()))
		s.Equal("1 hour", Now().SubHours(1).DiffInString(Now()))
		s.Equal("-1 minute", Now().AddMinutes(1).DiffInString(Now()))
		s.Equal("1 minute", Now().SubMinutes(1).DiffInString(Now()))
		s.Equal("-1 second", Now().AddSeconds(1).DiffInString(Now()))
		s.Equal("1 second", Now().SubSeconds(1).DiffInString(Now()))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInString() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInString())
		s.Zero(Now().DiffAbsInString(c))
		s.Zero(c.DiffAbsInString(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal("2019 years", c.DiffAbsInString())
		s.Equal("2019 years", Now().DiffAbsInString(c))
		s.Equal("just now", c.DiffAbsInString(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInString())
		s.Zero(Now().DiffAbsInString(c))
		s.Zero(c.DiffAbsInString(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInString())
		s.Zero(Now().DiffAbsInString(c))
		s.Zero(c.DiffAbsInString(c))
	})

	s.Run("valid carbon", func() {
		s.Equal("just now", Now().DiffAbsInString())
		s.Equal("1 year", Now().AddYearsNoOverflow(1).DiffAbsInString())
		s.Equal("1 year", Now().SubYearsNoOverflow(1).DiffAbsInString())
		s.Equal("1 month", Now().AddMonthsNoOverflow(1).DiffAbsInString())
		s.Equal("1 month", Now().SubMonthsNoOverflow(1).DiffAbsInString())
		s.Equal("1 day", Now().AddDays(1).DiffAbsInString())
		s.Equal("1 day", Now().SubDays(1).DiffAbsInString())
		s.Equal("1 hour", Now().AddHours(1).DiffAbsInString())
		s.Equal("1 hour", Now().SubHours(1).DiffAbsInString())
		s.Equal("1 minute", Now().AddMinutes(1).DiffAbsInString())
		s.Equal("1 minute", Now().SubMinutes(1).DiffAbsInString())
		s.Equal("1 second", Now().AddSeconds(1).DiffAbsInString())
		s.Equal("1 second", Now().SubSeconds(1).DiffAbsInString())

		s.Equal("just now", Parse("2020-08-05 13:14:15").DiffAbsInString(Now()))
		s.Equal("1 year", Now().AddYearsNoOverflow(1).DiffAbsInString(Now()))
		s.Equal("1 year", Now().SubYearsNoOverflow(1).DiffAbsInString(Now()))
		s.Equal("1 month", Now().AddMonthsNoOverflow(1).DiffAbsInString(Now()))
		s.Equal("1 month", Now().SubMonthsNoOverflow(1).DiffAbsInString(Now()))
		s.Equal("1 day", Now().AddDays(1).DiffAbsInString(Now()))
		s.Equal("1 day", Now().SubDays(1).DiffAbsInString(Now()))
		s.Equal("1 hour", Now().AddHours(1).DiffAbsInString(Now()))
		s.Equal("1 hour", Now().SubHours(1).DiffAbsInString(Now()))
		s.Equal("1 minute", Now().AddMinutes(1).DiffAbsInString(Now()))
		s.Equal("1 minute", Now().SubMinutes(1).DiffAbsInString(Now()))
		s.Equal("1 second", Now().AddSeconds(1).DiffAbsInString(Now()))
		s.Equal("1 second", Now().SubSeconds(1).DiffAbsInString(Now()))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffInDuration() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffInDuration())
		s.Zero(Now().DiffInDuration(c))
		s.Zero(c.DiffInDuration(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal("2562047h47m16.854775807s", c.DiffInDuration().String())
		s.Equal("-2562047h47m16.854775808s", Now().DiffInDuration(c).String())
		s.Equal("0s", c.DiffInDuration(c).String())
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffInDuration())
		s.Zero(Now().DiffInDuration(c))
		s.Zero(c.DiffInDuration(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffInDuration())
		s.Zero(Now().DiffInDuration(c))
		s.Zero(c.DiffInDuration(c))
	})

	s.Run("valid carbon", func() {
		s.Equal("0s", Now().DiffInDuration().String())
		s.Equal("-8760h0m0s", Now().AddYearsNoOverflow(1).DiffInDuration().String())
		s.Equal("8784h0m0s", Now().SubYearsNoOverflow(1).DiffInDuration().String())
		s.Equal("-744h0m0s", Now().AddMonthsNoOverflow(1).DiffInDuration().String())
		s.Equal("744h0m0s", Now().SubMonthsNoOverflow(1).DiffInDuration().String())
		s.Equal("-24h0m0s", Now().AddDays(1).DiffInDuration().String())
		s.Equal("24h0m0s", Now().SubDays(1).DiffInDuration().String())

		s.Equal("0s", Now().DiffInDuration(Now()).String())
		s.Equal("-8760h0m0s", Now().AddYearsNoOverflow(1).DiffInDuration(Now()).String())
		s.Equal("8784h0m0s", Now().SubYearsNoOverflow(1).DiffInDuration(Now()).String())
		s.Equal("-744h0m0s", Now().AddMonthsNoOverflow(1).DiffInDuration(Now()).String())
		s.Equal("744h0m0s", Now().SubMonthsNoOverflow(1).DiffInDuration(Now()).String())
		s.Equal("-24h0m0s", Now().AddDays(1).DiffInDuration(Now()).String())
		s.Equal("24h0m0s", Now().SubDays(1).DiffInDuration(Now()).String())
	})
}

func (s *DifferenceSuite) TestCarbon_DiffAbsInDuration() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(c.DiffAbsInDuration())
		s.Zero(Now().DiffAbsInDuration(c))
		s.Zero(c.DiffAbsInDuration(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal("2562047h47m16.854775807s", c.DiffAbsInDuration().String())
		s.Equal("2562047h47m16.854775807s", Now().DiffAbsInDuration(c).String())
		s.Equal("0s", c.DiffAbsInDuration(c).String())
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(c.DiffAbsInDuration())
		s.Zero(Now().DiffAbsInDuration(c))
		s.Zero(c.DiffAbsInDuration(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(c.DiffAbsInDuration())
		s.Zero(Now().DiffAbsInDuration(c))
		s.Zero(c.DiffAbsInDuration(c))
	})

	s.Run("valid carbon", func() {
		s.Equal("0s", Now().DiffAbsInDuration().String())
		s.Equal("8760h0m0s", Now().AddYearsNoOverflow(1).DiffAbsInDuration().String())
		s.Equal("8784h0m0s", Now().SubYearsNoOverflow(1).DiffAbsInDuration().String())
		s.Equal("744h0m0s", Now().AddMonthsNoOverflow(1).DiffAbsInDuration().String())
		s.Equal("744h0m0s", Now().SubMonthsNoOverflow(1).DiffAbsInDuration().String())
		s.Equal("24h0m0s", Now().AddDays(1).DiffAbsInDuration().String())
		s.Equal("24h0m0s", Now().SubDays(1).DiffAbsInDuration().String())

		s.Equal("0s", Now().DiffAbsInDuration(Now()).String())
		s.Equal("8760h0m0s", Now().AddYearsNoOverflow(1).DiffAbsInDuration(Now()).String())
		s.Equal("8784h0m0s", Now().SubYearsNoOverflow(1).DiffAbsInDuration(Now()).String())
		s.Equal("744h0m0s", Now().AddMonthsNoOverflow(1).DiffAbsInDuration(Now()).String())
		s.Equal("744h0m0s", Now().SubMonthsNoOverflow(1).DiffAbsInDuration(Now()).String())
		s.Equal("24h0m0s", Now().AddDays(1).DiffAbsInDuration(Now()).String())
		s.Equal("24h0m0s", Now().SubDays(1).DiffAbsInDuration(Now()).String())
	})
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Empty(c.DiffForHumans())
		s.Empty(Now().DiffForHumans(c))
		s.Empty(c.DiffForHumans(c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal("2019 years ago", c.DiffForHumans())
		s.Equal("2019 years after", Now().DiffForHumans(c))
		s.Equal("just now", c.DiffForHumans(c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Empty(c.DiffForHumans())
		s.Empty(Now().DiffForHumans(c))
		s.Empty(c.DiffForHumans(c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Empty(c.DiffForHumans())
		s.Empty(Now().DiffForHumans(c))
		s.Empty(c.DiffForHumans(c))
	})

	s.Run("nil lang", func() {
		c := Now()
		c.lang = nil
		s.Empty(c.DiffForHumans())
	})

	s.Run("valid carbon", func() {
		s.Equal("just now", Parse("2020-08-05 13:14:15").DiffForHumans())
		s.Equal("2 days ago", Parse("2020-08-03 13:14:15").DiffForHumans())
		s.Equal("2 days from now", Parse("2020-08-07 13:14:15").DiffForHumans())
		s.Equal("1 year from now", Now().AddYearsNoOverflow(1).DiffForHumans())
		s.Equal("1 year ago", Now().SubYearsNoOverflow(1).DiffForHumans())
		s.Equal("1 month from now", Now().AddMonthsNoOverflow(1).DiffForHumans())
		s.Equal("1 month ago", Now().SubMonthsNoOverflow(1).DiffForHumans())
		s.Equal("1 day from now", Now().AddDays(1).DiffForHumans())
		s.Equal("1 day ago", Now().SubDays(1).DiffForHumans())

		s.Equal("just now", Parse("2020-08-05 13:14:15").DiffForHumans(Now()))
		s.Equal("2 days before", Parse("2020-08-03 13:14:15").DiffForHumans(Now()))
		s.Equal("2 days after", Parse("2020-08-07 13:14:15").DiffForHumans(Now()))
		s.Equal("1 year after", Now().AddYearsNoOverflow(1).DiffForHumans(Now()))
		s.Equal("1 year before", Now().SubYearsNoOverflow(1).DiffForHumans(Now()))
		s.Equal("1 month after", Now().AddMonthsNoOverflow(1).DiffForHumans(Now()))
		s.Equal("1 month before", Now().SubMonthsNoOverflow(1).DiffForHumans(Now()))
		s.Equal("1 day after", Now().AddDays(1).DiffForHumans(Now()))
		s.Equal("1 day before", Now().SubDays(1).DiffForHumans(Now()))
	})
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_UkrainianWeek() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)
	before := Parse("2020-07-29 13:14:15", UTC).SetLocale("uk")
	after := Parse("2020-08-12 13:14:15", UTC).SetLocale("uk")

	s.Equal("тиждень тому", before.DiffForHumans())
	s.Equal("за тиждень", after.DiffForHumans())
	s.Equal("тиждень до", before.DiffForHumans(reference))
	s.Equal("тиждень після", after.DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Vietnamese() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 ngày trước", reference.Copy().SubDays(3).SetLocale("vi").DiffForHumans())
	s.Equal("3 ngày tới", reference.Copy().AddDays(3).SetLocale("vi").DiffForHumans())
	s.Equal("1 giờ tới", reference.Copy().AddHours(1).SetLocale("vi").DiffForHumans())
	s.Equal("3 ngày sau", reference.Copy().AddDays(3).SetLocale("vi").DiffForHumans(reference))
	s.Equal("3 ngày trước", reference.Copy().SubDays(3).SetLocale("vi").DiffForHumans(reference))

	s.Equal("Chín", Parse("2020-09-05").SetLocale("vi").ToShortMonthString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Polish() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("2 lata temu", reference.Copy().SubYears(2).SetLocale("pl").DiffForHumans())
	s.Equal("3 lata temu", reference.Copy().SubYears(3).SetLocale("pl").DiffForHumans())
	s.Equal("4 lata temu", reference.Copy().SubYears(4).SetLocale("pl").DiffForHumans())
	s.Equal("5 lat temu", reference.Copy().SubYears(5).SetLocale("pl").DiffForHumans())
	s.Equal("3 miesiące temu", reference.Copy().SubMonths(3).SetLocale("pl").DiffForHumans())
	s.Equal("3 tygodnie temu", reference.Copy().SubWeeks(3).SetLocale("pl").DiffForHumans())
	s.Equal("4 godziny temu", reference.Copy().SubHours(4).SetLocale("pl").DiffForHumans())
	s.Equal("3 minuty temu", reference.Copy().SubMinutes(3).SetLocale("pl").DiffForHumans())
	s.Equal("4 sekundy temu", reference.Copy().SubSeconds(4).SetLocale("pl").DiffForHumans())
	s.Equal("5 sekund temu", reference.Copy().SubSeconds(5).SetLocale("pl").DiffForHumans())

	after := reference.Copy().AddDays(3).SetLocale("pl")
	s.Equal("za 3 dni", after.DiffForHumans())
	s.Equal("3 dni po", after.DiffForHumans(reference))
	s.Equal("3 dni przed", reference.Copy().SubDays(3).SetLocale("pl").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Portuguese() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 dias atrás", reference.Copy().SubDays(3).SetLocale("pt").DiffForHumans())
	s.Equal("em 3 dias", reference.Copy().AddDays(3).SetLocale("pt").DiffForHumans())
	s.Equal("em 1 hora", reference.Copy().AddHours(1).SetLocale("pt").DiffForHumans())
	s.Equal("3 dias depois", reference.Copy().AddDays(3).SetLocale("pt").DiffForHumans(reference))
	s.Equal("3 dias antes", reference.Copy().SubDays(3).SetLocale("pt").DiffForHumans(reference))

	s.Equal("Sáb", reference.Copy().AddDays(3).SetLocale("pt").ToShortWeekString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Bulgarian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("преди 3 дни", reference.Copy().SubDays(3).SetLocale("bg").DiffForHumans())
	s.Equal("преди 1 година", reference.Copy().SubYears(1).SetLocale("bg").DiffForHumans())
	s.Equal("преди 2 часа", reference.Copy().SubHours(2).SetLocale("bg").DiffForHumans())

	after := reference.Copy().AddDays(3).SetLocale("bg")
	s.Equal("след 3 дни", after.DiffForHumans())
	s.Equal("след 5 минути", reference.Copy().AddMinutes(5).SetLocale("bg").DiffForHumans())
	s.Equal("3 дни след", after.DiffForHumans(reference))
	s.Equal("3 дни преди", reference.Copy().SubDays(3).SetLocale("bg").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Indonesian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 hari yang lalu", reference.Copy().SubDays(3).SetLocale("id").DiffForHumans())
	s.Equal("dalam 3 hari", reference.Copy().AddDays(3).SetLocale("id").DiffForHumans())
	s.Equal("dalam 1 jam", reference.Copy().AddHours(1).SetLocale("id").DiffForHumans())
	s.Equal("3 hari sesudah", reference.Copy().AddDays(3).SetLocale("id").DiffForHumans(reference))
	s.Equal("3 hari sebelum", reference.Copy().SubDays(3).SetLocale("id").DiffForHumans(reference))

	s.Equal("Musim Dingin", Parse("2020-12-05").SetLocale("id").Season())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Russian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("1 секунду назад", reference.Copy().SubSeconds(1).SetLocale("ru").DiffForHumans())
	s.Equal("1 минуту назад", reference.Copy().SubMinutes(1).SetLocale("ru").DiffForHumans())
	s.Equal("1 неделю назад", reference.Copy().SubWeeks(1).SetLocale("ru").DiffForHumans())
	s.Equal("через 1 неделю", reference.Copy().AddWeeks(1).SetLocale("ru").DiffForHumans())
	s.Equal("через 1 секунду", reference.Copy().AddSeconds(1).SetLocale("ru").DiffForHumans())
	s.Equal("2 недели назад", reference.Copy().SubWeeks(2).SetLocale("ru").DiffForHumans())
	s.Equal("5 секунд назад", reference.Copy().SubSeconds(5).SetLocale("ru").DiffForHumans())
	s.Equal("21 минуту назад", reference.Copy().SubMinutes(21).SetLocale("ru").DiffForHumans())
	s.Equal("через 31 секунду", reference.Copy().AddSeconds(31).SetLocale("ru").DiffForHumans())

	s.Equal("на 3 дня позже", reference.Copy().AddDays(3).SetLocale("ru").DiffForHumans(reference))
	s.Equal("на 3 дня раньше", reference.Copy().SubDays(3).SetLocale("ru").DiffForHumans(reference))
	s.Equal("на 1 неделю раньше", reference.Copy().SubWeeks(1).SetLocale("ru").DiffForHumans(reference))
	s.Equal("на 5 лет позже", reference.Copy().AddYears(5).SetLocale("ru").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Malay() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 hari lalu", reference.Copy().SubDays(3).SetLocale("ms-MY").DiffForHumans())
	s.Equal("dalam 3 hari", reference.Copy().AddDays(3).SetLocale("ms-MY").DiffForHumans())
	s.Equal("dalam 1 jam", reference.Copy().AddHours(1).SetLocale("ms-MY").DiffForHumans())
	s.Equal("selepas 3 hari", reference.Copy().AddDays(3).SetLocale("ms-MY").DiffForHumans(reference))
	s.Equal("sebelum 3 hari", reference.Copy().SubDays(3).SetLocale("ms-MY").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffInString_Russian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("1 неделя", reference.Copy().SubWeeks(1).SetLocale("ru").DiffInString())
	s.Equal("1 минута", reference.Copy().SubMinutes(1).SetLocale("ru").DiffInString())
	s.Equal("1 секунда", reference.Copy().SubSeconds(1).SetLocale("ru").DiffInString())
	s.Equal("-1 неделя", reference.Copy().AddWeeks(1).SetLocale("ru").DiffInString())
	s.Equal("2 недели", reference.Copy().SubWeeks(2).SetLocale("ru").DiffInString())
	s.Equal("21 минута", reference.Copy().SubMinutes(21).SetLocale("ru").DiffInString())

	s.Equal("1 неделя", reference.Copy().AddWeeks(1).SetLocale("ru").DiffAbsInString())
	s.Equal("1 минута", reference.Copy().AddMinutes(1).SetLocale("ru").DiffAbsInString())
	s.Equal("1 секунда", reference.Copy().SubSeconds(1).SetLocale("ru").DiffAbsInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Spanish() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("hace 3 días", reference.Copy().SubDays(3).SetLocale("es").DiffForHumans())
	s.Equal("dentro de 3 días", reference.Copy().AddDays(3).SetLocale("es").DiffForHumans())
	s.Equal("dentro de 1 hora", reference.Copy().AddHours(1).SetLocale("es").DiffForHumans())
	s.Equal("3 días después", reference.Copy().AddDays(3).SetLocale("es").DiffForHumans(reference))
	s.Equal("3 días antes", reference.Copy().SubDays(3).SetLocale("es").DiffForHumans(reference))

	s.Equal("Mié", reference.Copy().SetLocale("es").ToShortWeekString())
	s.Equal("Sáb", reference.Copy().AddDays(3).SetLocale("es").ToShortWeekString())
	s.Equal("Géminis", Parse("2020-06-05").SetLocale("es").Constellation())
	s.Equal("Cáncer", Parse("2020-07-05").SetLocale("es").Constellation())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Italian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 giorni fa", reference.Copy().SubDays(3).SetLocale("it").DiffForHumans())
	s.Equal("tra 3 giorni", reference.Copy().AddDays(3).SetLocale("it").DiffForHumans())
	s.Equal("tra 1 ora", reference.Copy().AddHours(1).SetLocale("it").DiffForHumans())
	s.Equal("3 giorni dopo", reference.Copy().AddDays(3).SetLocale("it").DiffForHumans(reference))
	s.Equal("3 giorni prima", reference.Copy().SubDays(3).SetLocale("it").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_French() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("il y a 3 jours", reference.Copy().SubDays(3).SetLocale("fr").DiffForHumans())
	s.Equal("dans 3 jours", reference.Copy().AddDays(3).SetLocale("fr").DiffForHumans())
	s.Equal("dans 1 heure", reference.Copy().AddHours(1).SetLocale("fr").DiffForHumans())
	s.Equal("après 3 jours", reference.Copy().AddDays(3).SetLocale("fr").DiffForHumans(reference))
	s.Equal("avant 3 jours", reference.Copy().SubDays(3).SetLocale("fr").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Dutch() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 jaar geleden", reference.Copy().SubYears(3).SetLocale("nl").DiffForHumans())
	s.Equal("1 jaar geleden", reference.Copy().SubYears(1).SetLocale("nl").DiffForHumans())
	s.Equal("2 uur geleden", reference.Copy().SubHours(2).SetLocale("nl").DiffForHumans())
	s.Equal("3 dagen geleden", reference.Copy().SubDays(3).SetLocale("nl").DiffForHumans())

	s.Equal("over 3 dagen", reference.Copy().AddDays(3).SetLocale("nl").DiffForHumans())
	s.Equal("over 5 jaar", reference.Copy().AddYears(5).SetLocale("nl").DiffForHumans())
	s.Equal("over 1 uur", reference.Copy().AddHours(1).SetLocale("nl").DiffForHumans())
	s.Equal("over 5 minuten", reference.Copy().AddMinutes(5).SetLocale("nl").DiffForHumans())

	s.Equal("3 dagen later", reference.Copy().AddDays(3).SetLocale("nl").DiffForHumans(reference))
	s.Equal("3 dagen eerder", reference.Copy().SubDays(3).SetLocale("nl").DiffForHumans(reference))
	s.Equal("2 jaar later", reference.Copy().AddYears(2).SetLocale("nl").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Afrikaans() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 dae gelede", reference.Copy().SubDays(3).SetLocale("af").DiffForHumans())
	s.Equal("oor 3 dae", reference.Copy().AddDays(3).SetLocale("af").DiffForHumans())
	s.Equal("oor 1 uur", reference.Copy().AddHours(1).SetLocale("af").DiffForHumans())
	s.Equal("3 dae na", reference.Copy().AddDays(3).SetLocale("af").DiffForHumans(reference))
	s.Equal("3 dae voor", reference.Copy().SubDays(3).SetLocale("af").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffInString_Dutch() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 jaar", reference.Copy().SubYears(3).SetLocale("nl").DiffInString())
	s.Equal("5 uur", reference.Copy().SubHours(5).SetLocale("nl").DiffAbsInString())
	s.Equal("2 maanden", reference.Copy().SubMonths(2).SetLocale("nl").DiffInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Swedish() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("för 3 dagar sedan", reference.Copy().SubDays(3).SetLocale("se").DiffForHumans())
	s.Equal("om 3 dagar", reference.Copy().AddDays(3).SetLocale("se").DiffForHumans())
	s.Equal("om 1 timme", reference.Copy().AddHours(1).SetLocale("se").DiffForHumans())
	s.Equal("3 dagar efter", reference.Copy().AddDays(3).SetLocale("se").DiffForHumans(reference))
	s.Equal("3 dagar innan", reference.Copy().SubDays(3).SetLocale("se").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_German() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("vor 3 Jahren", reference.Copy().SubYears(3).SetLocale("de").DiffForHumans())
	s.Equal("vor 2 Monaten", reference.Copy().SubMonths(2).SetLocale("de").DiffForHumans())
	s.Equal("vor 3 Tagen", reference.Copy().SubDays(3).SetLocale("de").DiffForHumans())
	s.Equal("vor 1 Tag", reference.Copy().SubDays(1).SetLocale("de").DiffForHumans())
	s.Equal("vor 2 Wochen", reference.Copy().SubWeeks(2).SetLocale("de").DiffForHumans())
	s.Equal("vor 2 Stunden", reference.Copy().SubHours(2).SetLocale("de").DiffForHumans())

	s.Equal("in 3 Tagen", reference.Copy().AddDays(3).SetLocale("de").DiffForHumans())
	s.Equal("in 5 Jahren", reference.Copy().AddYears(5).SetLocale("de").DiffForHumans())
	s.Equal("in 2 Monaten", reference.Copy().AddMonths(2).SetLocale("de").DiffForHumans())
	s.Equal("in 1 Monat", reference.Copy().AddMonths(1).SetLocale("de").DiffForHumans())
	s.Equal("in 5 Minuten", reference.Copy().AddMinutes(5).SetLocale("de").DiffForHumans())

	s.Equal("3 Tage danach", reference.Copy().AddDays(3).SetLocale("de").DiffForHumans(reference))
	s.Equal("3 Tage davor", reference.Copy().SubDays(3).SetLocale("de").DiffForHumans(reference))
	s.Equal("2 Jahre danach", reference.Copy().AddYears(2).SetLocale("de").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffInString_German() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 Jahre", reference.Copy().SubYears(3).SetLocale("de").DiffInString())
	s.Equal("3 Tage", reference.Copy().SubDays(3).SetLocale("de").DiffAbsInString())
	s.Equal("2 Monate", reference.Copy().SubMonths(2).SetLocale("de").DiffInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Hungarian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("most", reference.Copy().SetLocale("hu").DiffForHumans())

	s.Equal("3 éve", reference.Copy().SubYears(3).SetLocale("hu").DiffForHumans())
	s.Equal("2 hónapja", reference.Copy().SubMonths(2).SetLocale("hu").DiffForHumans())
	s.Equal("2 hete", reference.Copy().SubWeeks(2).SetLocale("hu").DiffForHumans())
	s.Equal("1 napja", reference.Copy().SubDays(1).SetLocale("hu").DiffForHumans())
	s.Equal("3 napja", reference.Copy().SubDays(3).SetLocale("hu").DiffForHumans())
	s.Equal("5 órája", reference.Copy().SubHours(5).SetLocale("hu").DiffForHumans())
	s.Equal("10 perce", reference.Copy().SubMinutes(10).SetLocale("hu").DiffForHumans())
	s.Equal("30 másodperce", reference.Copy().SubSeconds(30).SetLocale("hu").DiffForHumans())

	s.Equal("1 nap múlva", reference.Copy().AddDays(1).SetLocale("hu").DiffForHumans())
	s.Equal("3 nap múlva", reference.Copy().AddDays(3).SetLocale("hu").DiffForHumans())
	s.Equal("10 perc múlva", reference.Copy().AddMinutes(10).SetLocale("hu").DiffForHumans())

	s.Equal("3 évvel korábban", reference.Copy().SubYears(3).SetLocale("hu").DiffForHumans(reference))
	s.Equal("2 hónappal korábban", reference.Copy().SubMonths(2).SetLocale("hu").DiffForHumans(reference))
	s.Equal("2 héttel korábban", reference.Copy().SubWeeks(2).SetLocale("hu").DiffForHumans(reference))
	s.Equal("1 nappal korábban", reference.Copy().SubDays(1).SetLocale("hu").DiffForHumans(reference))
	s.Equal("3 nappal később", reference.Copy().AddDays(3).SetLocale("hu").DiffForHumans(reference))
	s.Equal("5 órával később", reference.Copy().AddHours(5).SetLocale("hu").DiffForHumans(reference))
	s.Equal("10 perccel később", reference.Copy().AddMinutes(10).SetLocale("hu").DiffForHumans(reference))
	s.Equal("30 másodperccel később", reference.Copy().AddSeconds(30).SetLocale("hu").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffInString_Hungarian() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 év", reference.Copy().SubYears(3).SetLocale("hu").DiffInString())
	s.Equal("3 nap", reference.Copy().SubDays(3).SetLocale("hu").DiffAbsInString())
	s.Equal("10 perc", reference.Copy().SubMinutes(10).SetLocale("hu").DiffInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Finnish() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("1 vuoden päästä", reference.Copy().AddYears(1).SetLocale("fi").DiffForHumans())
	s.Equal("3 vuoden päästä", reference.Copy().AddYears(3).SetLocale("fi").DiffForHumans())
	s.Equal("2 kuukauden päästä", reference.Copy().AddMonths(2).SetLocale("fi").DiffForHumans())
	s.Equal("2 viikon päästä", reference.Copy().AddWeeks(2).SetLocale("fi").DiffForHumans())
	s.Equal("1 päivän päästä", reference.Copy().AddDays(1).SetLocale("fi").DiffForHumans())
	s.Equal("3 päivän päästä", reference.Copy().AddDays(3).SetLocale("fi").DiffForHumans())
	s.Equal("5 tunnin päästä", reference.Copy().AddHours(5).SetLocale("fi").DiffForHumans())
	s.Equal("10 minuutin päästä", reference.Copy().AddMinutes(10).SetLocale("fi").DiffForHumans())
	s.Equal("30 sekunnin päästä", reference.Copy().AddSeconds(30).SetLocale("fi").DiffForHumans())

	s.Equal("1 päivä sitten", reference.Copy().SubDays(1).SetLocale("fi").DiffForHumans())
	s.Equal("3 päivää sitten", reference.Copy().SubDays(3).SetLocale("fi").DiffForHumans())
	s.Equal("3 päivää", reference.Copy().SubDays(3).SetLocale("fi").DiffInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_SlavicFeminine() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	// the feminine units change with a count that takes the "one" form
	s.Equal("1 годину тому", reference.Copy().SubHours(1).SetLocale("uk").DiffForHumans())
	s.Equal("за 1 годину", reference.Copy().AddHours(1).SetLocale("uk").DiffForHumans())
	s.Equal("1 хвилину тому", reference.Copy().SubMinutes(1).SetLocale("uk").DiffForHumans())
	s.Equal("за 21 хвилину", reference.Copy().AddMinutes(21).SetLocale("uk").DiffForHumans())
	s.Equal("31 секунду тому", reference.Copy().SubSeconds(31).SetLocale("uk").DiffForHumans())
	s.Equal("11 секунд тому", reference.Copy().SubSeconds(11).SetLocale("uk").DiffForHumans())
	s.Equal("за 22 хвилини", reference.Copy().AddMinutes(22).SetLocale("uk").DiffForHumans())
	s.Equal("5 хвилин тому", reference.Copy().SubMinutes(5).SetLocale("uk").DiffForHumans())
	s.Equal("1 година", reference.Copy().SubHours(1).SetLocale("uk").DiffInString())

	s.Equal("1 godzinę temu", reference.Copy().SubHours(1).SetLocale("pl").DiffForHumans())
	s.Equal("za 1 godzinę", reference.Copy().AddHours(1).SetLocale("pl").DiffForHumans())
	s.Equal("1 minutę temu", reference.Copy().SubMinutes(1).SetLocale("pl").DiffForHumans())
	s.Equal("za 1 sekundę", reference.Copy().AddSeconds(1).SetLocale("pl").DiffForHumans())
	s.Equal("za 2 godziny", reference.Copy().AddHours(2).SetLocale("pl").DiffForHumans())
	s.Equal("21 minut temu", reference.Copy().SubMinutes(21).SetLocale("pl").DiffForHumans())
	s.Equal("1 godzina", reference.Copy().SubHours(1).SetLocale("pl").DiffInString())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_SlavicPlurals() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	// the "one" form is also used for 21, 31, ... and the "few" form for 22-24, 32-34, ...
	s.Equal("21 год назад", reference.Copy().SubYears(21).SetLocale("ru").DiffForHumans())
	s.Equal("22 года назад", reference.Copy().SubYears(22).SetLocale("ru").DiffForHumans())
	s.Equal("25 лет назад", reference.Copy().SubYears(25).SetLocale("ru").DiffForHumans())
	s.Equal("11 лет назад", reference.Copy().SubYears(11).SetLocale("ru").DiffForHumans())
	s.Equal("через 21 час", reference.Copy().AddHours(21).SetLocale("ru").DiffForHumans())
	s.Equal("23 часа назад", reference.Copy().SubHours(23).SetLocale("ru").DiffForHumans())
	s.Equal("31 минуту назад", reference.Copy().SubMinutes(31).SetLocale("ru").DiffForHumans())
	s.Equal("32 минуты назад", reference.Copy().SubMinutes(32).SetLocale("ru").DiffForHumans())

	s.Equal("21 рік тому", reference.Copy().SubYears(21).SetLocale("uk").DiffForHumans())
	s.Equal("22 роки тому", reference.Copy().SubYears(22).SetLocale("uk").DiffForHumans())
	s.Equal("25 років тому", reference.Copy().SubYears(25).SetLocale("uk").DiffForHumans())
	s.Equal("21 годину тому", reference.Copy().SubHours(21).SetLocale("uk").DiffForHumans())
	s.Equal("23 години тому", reference.Copy().SubHours(23).SetLocale("uk").DiffForHumans())

	s.Equal("22 lata temu", reference.Copy().SubYears(22).SetLocale("pl").DiffForHumans())
	s.Equal("24 lata temu", reference.Copy().SubYears(24).SetLocale("pl").DiffForHumans())
	s.Equal("25 lat temu", reference.Copy().SubYears(25).SetLocale("pl").DiffForHumans())
	s.Equal("12 lat temu", reference.Copy().SubYears(12).SetLocale("pl").DiffForHumans())
	s.Equal("21 lat temu", reference.Copy().SubYears(21).SetLocale("pl").DiffForHumans())
	s.Equal("22 godziny temu", reference.Copy().SubHours(22).SetLocale("pl").DiffForHumans())
	s.Equal("23 minuty temu", reference.Copy().SubMinutes(23).SetLocale("pl").DiffForHumans())
	s.Equal("22 sekundy temu", reference.Copy().SubSeconds(22).SetLocale("pl").DiffForHumans())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_ArabicPlurals() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("قبل 1 سنة", reference.Copy().SubYears(1).SetLocale("ar").DiffForHumans())
	s.Equal("قبل 2 سنتين", reference.Copy().SubYears(2).SetLocale("ar").DiffForHumans())
	s.Equal("قبل 3 سنوات", reference.Copy().SubYears(3).SetLocale("ar").DiffForHumans())
	s.Equal("قبل 11 سنة", reference.Copy().SubYears(11).SetLocale("ar").DiffForHumans())
	s.Equal("خلال 11 ساعة", reference.Copy().AddHours(11).SetLocale("ar").DiffForHumans())
	s.Equal("قبل 21 دقيقة", reference.Copy().SubMinutes(21).SetLocale("ar").DiffForHumans())
	s.Equal("خلال 5 أيام", reference.Copy().AddDays(5).SetLocale("ar").DiffForHumans())
	s.Equal("خلال 6 أيام", reference.Copy().AddDays(6).SetLocale("ar").DiffForHumans())
	s.Equal("قبل 45 ثانية", reference.Copy().SubSeconds(45).SetLocale("ar").DiffForHumans())
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_SlavicAccusative() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	uk := reference.Copy().SetLocale("uk")
	s.Equal("1 годину тому", uk.SubHours(1).DiffForHumans())
	s.Equal("1 хвилину тому", uk.SubMinutes(1).DiffForHumans())
	s.Equal("1 секунду тому", uk.SubSeconds(1).DiffForHumans())
	s.Equal("за 1 годину", uk.AddHours(1).DiffForHumans())
	s.Equal("за 1 хвилину", uk.AddMinutes(1).DiffForHumans())
	s.Equal("за 1 секунду", uk.AddSeconds(1).DiffForHumans())
	s.Equal("31 хвилину тому", uk.SubMinutes(31).DiffForHumans())
	s.Equal("за 22 хвилини", uk.AddMinutes(22).DiffForHumans())
	s.Equal("5 секунд тому", uk.SubSeconds(5).DiffForHumans())

	pl := reference.Copy().SetLocale("pl")
	s.Equal("1 godzinę temu", pl.SubHours(1).DiffForHumans())
	s.Equal("1 minutę temu", pl.SubMinutes(1).DiffForHumans())
	s.Equal("1 sekundę temu", pl.SubSeconds(1).DiffForHumans())
	s.Equal("za 1 godzinę", pl.AddHours(1).DiffForHumans())
	s.Equal("za 1 minutę", pl.AddMinutes(1).DiffForHumans())
	s.Equal("za 1 sekundę", pl.AddSeconds(1).DiffForHumans())
	s.Equal("21 minut temu", pl.SubMinutes(21).DiffForHumans())
	s.Equal("za 22 minuty", pl.AddMinutes(22).DiffForHumans())

	// a duration on its own stays in the nominative
	s.Equal("1 година", uk.DiffInString(uk.AddHours(1)))
	s.Equal("1 minuta", pl.DiffInString(pl.AddMinutes(1)))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_Turkish() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("3 gün önce", reference.Copy().SubDays(3).SetLocale("tr").DiffForHumans())
	s.Equal("3 gün sonra", reference.Copy().AddDays(3).SetLocale("tr").DiffForHumans())
	s.Equal("bir saat sonra", reference.Copy().AddHours(1).SetLocale("tr").DiffForHumans())
	s.Equal("3 gün sonra", reference.Copy().AddDays(3).SetLocale("tr").DiffForHumans(reference))
	s.Equal("3 gün önce", reference.Copy().SubDays(3).SetLocale("tr").DiffForHumans(reference))
}

func (s *DifferenceSuite) TestCarbon_DiffForHumans_RomanianPlurals() {
	reference := Parse("2020-08-05 13:14:15", UTC)
	SetTestNow(reference)

	s.Equal("1 an în urmă", reference.Copy().SubYears(1).SetLocale("ro").DiffForHumans())
	s.Equal("19 ani în urmă", reference.Copy().SubYears(19).SetLocale("ro").DiffForHumans())
	s.Equal("20 de ani în urmă", reference.Copy().SubYears(20).SetLocale("ro").DiffForHumans())
	s.Equal("101 ani în urmă", reference.Copy().SubYears(101).SetLocale("ro").DiffForHumans())
	s.Equal("120 de ani în urmă", reference.Copy().SubYears(120).SetLocale("ro").DiffForHumans())
	s.Equal("23 de ore de acum", reference.Copy().AddHours(23).SetLocale("ro").DiffForHumans())
	s.Equal("30 de minute în urmă", reference.Copy().SubMinutes(30).SetLocale("ro").DiffForHumans())
	s.Equal("45 de secunde înainte", reference.Copy().SubSeconds(45).SetLocale("ro").DiffForHumans(reference))
	s.Equal("30 de minute", reference.Copy().SetLocale("ro").DiffInString(reference.AddMinutes(30)))
}

func (s *DifferenceSuite) TestCarbon_getDiffInMonths() {
	s.Run("nil carbon", func() {
		var c *Carbon
		s.Zero(getDiffInMonths(Now(), c))
		s.Zero(getDiffInMonths(c, Now()))
		s.Zero(getDiffInMonths(c, c))
	})

	s.Run("zero carbon", func() {
		c := NewCarbon()
		s.Equal(int64(-24236), getDiffInMonths(Now(), c))
		s.Equal(int64(24235), getDiffInMonths(c, Now()))
		s.Equal(int64(0), getDiffInMonths(c, c))
	})

	s.Run("empty carbon", func() {
		c := Parse("")
		s.Zero(getDiffInMonths(Now(), c))
		s.Zero(getDiffInMonths(c, Now()))
		s.Zero(getDiffInMonths(c, c))
	})

	s.Run("error carbon", func() {
		c := Parse("xxx")
		s.Zero(getDiffInMonths(Now(), c))
		s.Zero(getDiffInMonths(c, Now()))
		s.Zero(getDiffInMonths(c, c))
	})

	s.Run("valid carbon", func() {
		s.Equal(int64(0), getDiffInMonths(Parse("2020-08-05 13:14:15"), Parse("2020-08-05 13:14:15")))
		s.Equal(int64(1), getDiffInMonths(Parse("2020-07-05 13:14:15"), Parse("2020-08-05 13:14:15")))
		s.Equal(int64(-1), getDiffInMonths(Parse("2020-09-05 13:14:15"), Parse("2020-08-05 13:14:15")))
	})
}

// https://github.com/dromara/carbon/issues/255
func (s *DifferenceSuite) TestCarbon_Issue255() {
	s.Equal(int64(0), Parse("2024-10-11").DiffInMonths(Parse("2024-11-10")))
	s.Equal(int64(0), Parse("2024-11-10").DiffInMonths(Parse("2024-10-11")))
	s.Equal(int64(1), Parse("2024-10-11").DiffInMonths(Parse("2024-11-11")))
	s.Equal(int64(-1), Parse("2024-11-11").DiffInMonths(Parse("2024-10-11")))
	s.Equal(int64(0), Parse("2024-10-11 23:59:00").DiffInMonths(Parse("2024-11-11 00:00:00")))
	s.Equal(int64(-23), Parse("2020-08-05 13:14:15").DiffInMonths(Parse("2018-08-28 13:14:59")))
	s.Equal(int64(23), Parse("2018-08-28 13:14:59").DiffInMonths(Parse("2020-08-05 13:14:15")))
	s.Equal(int64(11999), Parse("1024-12-25 13:14:20").DiffInMonths(Parse("2024-12-25 13:14:19")))
}

// TestCarbon_diff tests the internal diff function for 100% coverage
func (s *DifferenceSuite) TestCarbon_diff() {
	s.Run("same time", func() {
		now := Parse("2020-08-05 13:14:15")
		unit, value := now.diff(now)
		s.Equal("now", unit)
		s.Equal(int64(0), value)
	})

	s.Run("years difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2022-08-05 13:14:15")
		unit, value := start.diff(end)
		s.Equal("year", unit)
		s.Equal(int64(2), value)
	})

	s.Run("months difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-10-05 13:14:15")
		unit, value := start.diff(end)
		s.Equal("month", unit)
		s.Equal(int64(2), value)
	})

	s.Run("weeks difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-19 13:14:15")
		unit, value := start.diff(end)
		s.Equal("week", unit)
		s.Equal(int64(2), value)
	})

	s.Run("days difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-07 13:14:15")
		unit, value := start.diff(end)
		s.Equal("day", unit)
		s.Equal(int64(2), value)
	})

	s.Run("hours difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-05 15:14:15")
		unit, value := start.diff(end)
		s.Equal("hour", unit)
		s.Equal(int64(2), value)
	})

	s.Run("minutes difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-05 13:16:15")
		unit, value := start.diff(end)
		s.Equal("minute", unit)
		s.Equal(int64(2), value)
	})

	s.Run("seconds difference", func() {
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-05 13:14:17")
		unit, value := start.diff(end)
		s.Equal("second", unit)
		s.Equal(int64(2), value)
	})

	s.Run("edge case - all units zero", func() {
		// This should trigger the final return "now", 0
		start := Parse("2020-08-05 13:14:15")
		end := Parse("2020-08-05 13:14:15")
		unit, value := start.diff(end)
		s.Equal("now", unit)
		s.Equal(int64(0), value)
	})

	s.Run("edge case - very small difference", func() {
		// Test case where all absolute differences are 0 but secondsDiff is not 0
		// This should trigger the final return "now", 0
		start := Parse("2020-08-05 13:14:15.000000001")
		end := Parse("2020-08-05 13:14:15.000000002")
		unit, value := start.diff(end)
		s.Equal("now", unit)
		s.Equal(int64(0), value)
	})
}
