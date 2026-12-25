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
