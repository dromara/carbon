package carbon

import "testing"

func TestWeekendInputReuse(t *testing.T) {
	days := []Weekday{Saturday}
	sat := CreateFromDate(2025, 4, 12, "UTC").SetWeekendDays(days)
	copyOfSat := sat.Copy()
	days[0] = Sunday
	if !sat.IsWeekend() || !copyOfSat.IsWeekend() {
		t.Fatal("reusing the input slice changed the configured weekend")
	}
}
