// Package civil resolves local calendar dates at clock changes.
package civil

import "time"

// ClockChangeWindow is how far around a boundary to look for a clock change.
// It is longer than any clock change in the time zone database (the biggest
// ones move clocks by a whole day).
const ClockChangeWindow = 48 * time.Hour

// StartOfDay returns the first instant of the given local date.
// time.Date may not pick it when a clock change happens at midnight:
//   - where clocks jump from 00:00 to 01:00 (Chile, Cuba and the Azores do
//     this), midnight does not exist and time.Date may resolve it to 23:00 of
//     the day before. The first instant is then the clock change itself;
//   - where clocks go back from 01:00 to 00:00, midnight happens twice and
//     time.Date may pick the second occurrence. Use the earlier one.
func StartOfDay(year int, month time.Month, day int, loc *time.Location) time.Time {
	result := time.Date(year, month, day, 0, 0, 0, 0, loc)
	midnight := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	_, offset := result.Zone()
	if WallClock(result).Before(midnight) {
		// the clock change comes after result and no later than the moment
		// result's offset would show midnight
		limit := midnight.Add(-time.Duration(offset) * time.Second).In(loc)
		return FirstOffsetChange(result, limit)
	}
	_, previousOffset := result.Add(-ClockChangeWindow).Zone()
	earlier := result.Add(time.Duration(offset-previousOffset) * time.Second)
	if earlier.Before(result) && WallClock(earlier).Equal(WallClock(result)) {
		result = earlier
	}
	return result
}

// FirstOffsetChange returns the first instant after from, up to to, whose UTC
// offset differs from the offset of from. Clock changes happen on whole
// seconds, so it searches whole seconds. It returns from when the offset of to
// is the same as the offset of from.
// It does the job of time.Time.ZoneBounds, which needs Go 1.19.
func FirstOffsetChange(from, to time.Time) time.Time {
	_, want := from.Zone()
	if _, got := to.Zone(); got == want {
		return from
	}
	loc := from.Location()
	low, high := from.Unix(), to.Unix()
	for high-low > 1 {
		mid := low + (high-low)/2
		if _, got := time.Unix(mid, 0).In(loc).Zone(); got == want {
			low = mid
		} else {
			high = mid
		}
	}
	return time.Unix(high, 0).In(loc)
}

// WallClock returns the local date and clock fields of t as a UTC time, so two
// instants can be compared by what a wall clock shows.
func WallClock(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}
