package carbon

import "testing"

func TestCompoundClockFold(t *testing.T) {
	c := CreateFromTimestamp(1730615400, "America/New_York")
	if c.Hour() != 1 || c.Minute() != 30 {
		t.Fatalf("unexpected local time: %v", c)
	}
	for _, got := range []*Carbon{
		c.Copy().SetDate(2024, 11, 3),
		c.Copy().SetTime(1, 30, 0),
		c.Copy().SetDateTimeNano(2024, 11, 3, 1, 30, 0, 0),
	} {
		if !got.Eq(c) {
			t.Errorf("got %v, want %v", got.StdTime(), c.StdTime())
		}
	}
}

func TestCompoundClockSeason(t *testing.T) {
	const zone = "America/New_York"
	// The first 01:30 is 05:30 UTC. An ordinary starting time must
	// produce the same result regardless of its daylight saving offset.
	first := CreateFromTimestamp(1730611800, zone)
	for _, month := range []int{1, 7} {
		c := CreateFromDateTime(2024, month, 15, 1, 30, 0, zone)
		for _, got := range []*Carbon{
			c.Copy().SetDate(2024, 11, 3),
			c.Copy().SetDateMilli(2024, 11, 3, 0),
			c.Copy().SetDateMicro(2024, 11, 3, 0),
			c.Copy().SetDateNano(2024, 11, 3, 0),
			c.Copy().SetDateTime(2024, 11, 3, 1, 30, 0),
			c.Copy().SetDateTimeMilli(2024, 11, 3, 1, 30, 0, 0),
			c.Copy().SetDateTimeMicro(2024, 11, 3, 1, 30, 0, 0),
			c.Copy().SetDateTimeNano(2024, 11, 3, 1, 30, 0, 0),
		} {
			if !got.Eq(first) {
				t.Errorf("from month %d: got %v, want %v", month, got.StdTime(), first.StdTime())
			}
		}
	}

	evening := CreateFromDateTime(2024, 11, 3, 20, 0, 0, zone)
	for _, got := range []*Carbon{
		evening.Copy().SetTime(1, 30, 0),
		evening.Copy().SetTimeMilli(1, 30, 0, 0),
		evening.Copy().SetTimeMicro(1, 30, 0, 0),
		evening.Copy().SetTimeNano(1, 30, 0, 0),
	} {
		if !got.Eq(first) {
			t.Errorf("from evening: got %v, want %v", got.StdTime(), first.StdTime())
		}
	}
}

func TestSetMinuteAfterMidnightRollback(t *testing.T) {
	// The clock went back at 00:01. Only the first minute of this day
	// repeated, so 00:30 is unambiguous but 00:00 is not.
	c := CreateFromDateTime(2010, 11, 7, 0, 30, 0, "America/St_Johns")
	want := c.SubMinutes(30)
	if got := c.Copy().SetMinute(0); !got.Eq(want) {
		t.Fatalf("got %v, want %v", got.StdTime(), want.StdTime())
	}
}
