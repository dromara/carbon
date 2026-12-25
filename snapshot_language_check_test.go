package carbon

import "testing"

func TestSnapshotCustomLanguage(t *testing.T) {
	lang := NewLanguage().SetLocale("en")
	lang.SetResources(map[string]string{"months": "One|2|3|4|5|6|7|8|9|10|11|12"})
	c := CreateFromDate(2025, 1, 1, "UTC").SetLanguage(lang)
	lang.SetResources(map[string]string{"months": "Changed|2|3|4|5|6|7|8|9|10|11|12"})
	if got := c.ToMonthString(); got != "One" {
		t.Fatalf("month after updating source language = %q", got)
	}
}
