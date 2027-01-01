package carbon_test

import (
	"testing"

	"github.com/dromara/carbon/v2"
)

func TestZuluLayoutsUseUTC(t *testing.T) {
	for _, tc := range []struct {
		layout, format, fraction string
	}{
		{carbon.ISO8601ZuluLayout, carbon.ISO8601ZuluFormat, ""},
		{carbon.ISO8601ZuluMilliLayout, carbon.ISO8601ZuluMilliFormat, ".123"},
		{carbon.ISO8601ZuluMicroLayout, carbon.ISO8601ZuluMicroFormat, ".123456"},
		{carbon.ISO8601ZuluNanoLayout, carbon.ISO8601ZuluNanoFormat, ".123456789"},
	} {
		t.Run(tc.layout, func(t *testing.T) {
			local := "2026-01-02 00:00:00" + tc.fraction
			instant := carbon.Parse(local, carbon.Seoul)
			want := "2026-01-01T15:00:00" + tc.fraction + "Z"
			if got := instant.Layout(tc.layout); got != want {
				t.Errorf("Layout = %q, want %q", got, want)
			}
			if got := instant.Format(tc.format, carbon.NewYork); got != want {
				t.Errorf("Format = %q, want %q", got, want)
			}
			if instant.Hour() != 0 {
				t.Error("formatting changed the original time zone")
			}

			for name, got := range map[string]*carbon.Carbon{
				"ParseByLayout":  carbon.ParseByLayout(want, tc.layout, carbon.Seoul),
				"ParseByFormat":  carbon.ParseByFormat(want, tc.format, carbon.Seoul),
				"ParseByLayouts": carbon.ParseByLayouts(want, []string{carbon.DateLayout, tc.layout}, carbon.Seoul),
				"ParseByFormats": carbon.ParseByFormats(want, []string{carbon.DateFormat, tc.format}, carbon.Seoul),
			} {
				if got.IsInvalid() || !got.StdTime().Equal(instant.StdTime()) || got.Hour() != 0 {
					t.Errorf("%s = %v, want %s in Seoul", name, got, local)
				}
			}
		})
	}
}
