package carbon

import "testing"

func TestNilSettingErrors(t *testing.T) {
	var c *Carbon
	if c.SetLayout("") != nil || c.SetFormat("") != nil || c.SetTimezone("") != nil ||
		c.SetLocation(nil) != nil || c.SetLocale("") != nil {
		t.Fatal("expected setters to preserve a nil receiver")
	}
	if !NewCarbon().SetLocation(nil).HasError() || !NewCarbon().SetTimezone("").HasError() {
		t.Fatal("expected invalid settings to report errors")
	}
}
