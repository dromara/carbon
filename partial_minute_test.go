package carbon

import "testing"

func TestPartialMinute(t *testing.T) {
	c := CreateFromDateTime(1972, 1, 7, 0, 44, 45, "Africa/Monrovia")
	if c.HasError() {
		t.Fatal(c.Error)
	}
	start := c.StartOfMinute()
	if got := start.ToDateTimeString(); got != "1972-01-07 00:44:30" {
		t.Fatalf("unexpected start of minute: %s", got)
	}
	if !start.StartOfMinute().Eq(start) {
		t.Fatal("start of minute should be idempotent")
	}
}
