package carbon

import (
	"time"

	"github.com/dromara/carbon/v2/internal/civil"
)

// periodStartYear rounds down to a multiple of years, including before year zero.
func periodStartYear(year, years int) int {
	remainder := year % years
	if remainder < 0 {
		remainder += years
	}
	return year - remainder
}

// StartOfCentury returns a Carbon instance for start of the century.
func (c *Carbon) StartOfCentury() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.startBoundary(periodStartYear(c.Year(), YearsPerCentury), MinMonth, MinDay)
}

// EndOfCentury returns a Carbon instance for end of the century.
func (c *Carbon) EndOfCentury() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.endBoundary(periodStartYear(c.Year(), YearsPerCentury)+YearsPerCentury-1, MaxMonth, MaxDay)
}

// StartOfDecade returns a Carbon instance for start of the decade.
func (c *Carbon) StartOfDecade() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.startBoundary(periodStartYear(c.Year(), YearsPerDecade), MinMonth, MinDay)
}

// EndOfDecade returns a Carbon instance for end of the decade.
func (c *Carbon) EndOfDecade() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.endBoundary(periodStartYear(c.Year(), YearsPerDecade)+YearsPerDecade-1, MaxMonth, MaxDay)
}

// StartOfYear returns a Carbon instance for start of the year.
func (c *Carbon) StartOfYear() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.startBoundary(c.Year(), MinMonth, MinDay)
}

// EndOfYear returns a Carbon instance for end of the year.
func (c *Carbon) EndOfYear() *Carbon {
	if c.IsInvalid() {
		return c
	}
	return c.endBoundary(c.Year(), MaxMonth, MaxDay)
}

// StartOfQuarter returns a Carbon instance for start of the quarter.
func (c *Carbon) StartOfQuarter() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, quarter := c.Year(), c.Quarter()
	return c.startBoundary(year, 3*quarter-2, MinDay)
}

// EndOfQuarter returns a Carbon instance for end of the quarter.
func (c *Carbon) EndOfQuarter() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, quarter := c.Year(), c.Quarter()
	var quarterDays = [4]int{31, 30, 30, 31} // Q1, Q2, Q3, Q4
	day := quarterDays[quarter-1]
	return c.endBoundary(year, 3*quarter, day)
}

// StartOfMonth returns a Carbon instance for start of the month.
func (c *Carbon) StartOfMonth() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, _ := c.Date()
	return c.startBoundary(year, month, MinDay)
}

// EndOfMonth returns a Carbon instance for end of the month.
func (c *Carbon) EndOfMonth() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, _ := c.Date()
	return c.endBoundary(year, month+1, 0)
}

// StartOfWeek returns a Carbon instance for start of the week.
func (c *Carbon) StartOfWeek() *Carbon {
	if c.IsInvalid() {
		return c
	}
	dayOfWeek, weekStartsAt := c.StdTime().Weekday(), c.WeekStartsAt()
	// step back on the calendar date, not the clock: going back whole days
	// from a clock time that does not exist on the target day lands a day early
	year, month, day := c.Date()
	return c.startBoundary(year, month, day-int(DaysPerWeek+dayOfWeek-weekStartsAt)%DaysPerWeek)
}

// EndOfWeek returns a Carbon instance for end of the week.
func (c *Carbon) EndOfWeek() *Carbon {
	if c.IsInvalid() {
		return c
	}
	dayOfWeek, weekEndsAt := c.StdTime().Weekday(), c.WeekEndsAt()
	year, month, day := c.Date()
	return c.endBoundary(year, month, day+int(DaysPerWeek-dayOfWeek+weekEndsAt)%DaysPerWeek)
}

// StartOfDay returns a Carbon instance for start of the day.
func (c *Carbon) StartOfDay() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, day := c.Date()
	return c.startBoundary(year, month, day)
}

// EndOfDay returns a Carbon instance for end of the day.
func (c *Carbon) EndOfDay() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, day := c.Date()
	return c.endBoundary(year, month, day)
}

// startBoundary returns the first instant of the given local date.
func (c *Carbon) startBoundary(year, month, day int) *Carbon {
	result := c.Copy()
	result.time = civil.StartOfDay(year, time.Month(month), day, c.StdTime().Location())
	return result
}

// endBoundary returns the last instant of the given local date.
//   - where clocks go back from 24:00 to 23:00 (as in Chile), the last hour of
//     the date happens twice and time.Date may pick the first occurrence, which
//     is an hour before the date really ends. Use the later occurrence;
//   - where clocks jump forward over the end of the date (Pyongyang went from
//     23:30 to 00:00 on 2018-05-04), the date ends right before the jump.
func (c *Carbon) endBoundary(year, month, day int) *Carbon {
	result := c.create(year, month, day, MaxHour, MaxMinute, MaxSecond, MaxNanosecond)
	wall := time.Date(year, time.Month(month), day, MaxHour, MaxMinute, MaxSecond, MaxNanosecond, time.UTC)
	if end, ok := skippedBoundary(result.time, wall, false); ok {
		result.time = end
		return result
	}
	_, offset := result.time.Zone()
	_, nextOffset := result.time.Add(civil.ClockChangeWindow).Zone()
	later := result.time.Add(time.Duration(offset-nextOffset) * time.Second)
	if later.After(result.time) && civil.WallClock(later).Equal(civil.WallClock(result.time)) {
		result.time = later
	}
	return result
}

// skippedBoundary handles a boundary whose local time is skipped because the
// clocks jump forward over it (for example, Chatham jumps from 02:45 to 03:45).
// time.Date then moves the boundary by the size of the jump, to before or after
// the jump, so it can land in another hour or on another day. If wall (the
// wanted local time, as a UTC time) is skipped, it returns the first instant
// after the jump for a start boundary, or the last instant before it for an end
// boundary, and true. Otherwise it returns t and false.
func skippedBoundary(t, wall time.Time, start bool) (time.Time, bool) {
	// how far the local time of t is from wall
	_, offset := t.Zone()
	shift := t.Add(time.Duration(offset) * time.Second).Sub(wall)
	if shift == 0 {
		return t, false
	}
	// one of t and t - shift is before the jump and the other is after it
	before, after := t, t.Add(-shift)
	if shift > 0 {
		before, after = after, before
	}
	jump := civil.FirstOffsetChange(before, after)
	if start {
		return jump, true
	}
	return jump.Add(-time.Nanosecond), true
}

// StartOfHour returns a Carbon instance for start of the hour.
func (c *Carbon) StartOfHour() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, day := c.Date()
	return c.hourBoundary(year, month, day, MinMinute, MinSecond, MinNanosecond, true)
}

// EndOfHour returns a Carbon instance for end of the hour.
func (c *Carbon) EndOfHour() *Carbon {
	if c.IsInvalid() {
		return c
	}
	year, month, day := c.Date()
	return c.hourBoundary(year, month, day, MaxMinute, MaxSecond, MaxNanosecond, false)
}

// hourBoundary selects the receiver's occurrence when the boundary is ambiguous,
// and the first or last instant of the hour when the clocks skip the boundary.
func (c *Carbon) hourBoundary(year, month, day, minute, second, nanosecond int, start bool) *Carbon {
	result := c.create(year, month, day, c.Hour(), minute, second, nanosecond)
	wall := time.Date(year, time.Month(month), day, c.Hour(), minute, second, nanosecond, time.UTC)
	if boundary, ok := skippedBoundary(result.time, wall, start); ok {
		result.time = boundary
		return result
	}
	_, offset := c.StdTime().Zone()
	_, boundaryOffset := result.time.Zone()
	alternative := result.time.Add(time.Duration(boundaryOffset-offset) * time.Second)
	_, alternativeOffset := alternative.Zone()
	// An equal offset means the alternative has the same local date and clock
	// fields as the original boundary. Otherwise that occurrence does not exist
	// (for example, 01:00 after Lord Howe's half-hour rollback).
	if alternativeOffset == offset {
		result.time = alternative
	}
	return result
}

// StartOfMinute returns a Carbon instance for start of the minute.
func (c *Carbon) StartOfMinute() *Carbon {
	if c.IsInvalid() {
		return c
	}
	elapsed := time.Duration(c.Second())*time.Second + time.Duration(c.Nanosecond())
	result := c.Copy()
	result.time = result.time.Add(-elapsed)
	return result
}

// EndOfMinute returns a Carbon instance for end of the minute.
func (c *Carbon) EndOfMinute() *Carbon {
	if c.IsInvalid() {
		return c
	}
	elapsed := time.Duration(c.Second())*time.Second + time.Duration(c.Nanosecond())
	result := c.Copy()
	result.time = result.time.Add(time.Minute - time.Nanosecond - elapsed)
	return result
}

// StartOfSecond returns a Carbon instance for start of the second.
func (c *Carbon) StartOfSecond() *Carbon {
	if c.IsInvalid() {
		return c
	}
	result := c.Copy()
	result.time = result.time.Truncate(time.Second)
	return result
}

// EndOfSecond returns a Carbon instance for end of the second.
func (c *Carbon) EndOfSecond() *Carbon {
	if c.IsInvalid() {
		return c
	}
	result := c.Copy()
	result.time = result.time.Truncate(time.Second).Add(time.Second - time.Nanosecond)
	return result
}
