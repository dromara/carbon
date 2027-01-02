package carbon

import (
	"fmt"
	"time"
)

// parseInLocation works like time.ParseInLocation, but keeps the date of a local
// time that the clocks skip at midnight.
func parseInLocation(layout, value string, loc *Location) (StdTime, error) {
	t, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		return t, err
	}
	// t can only be on the wrong day if clocks go forward shortly after it
	_, offset := t.Zone()
	if _, nextOffset := t.Add(clockChangeWindow).Zone(); nextOffset <= offset {
		return t, nil
	}
	// a value with a time zone of its own is an exact time and stays as it is
	if wall, _ := time.ParseInLocation(layout, value, time.UTC); wall.Location() == time.UTC {
		t = keepDate(t, wall)
	}
	return t, nil
}

// Parse parses a time string as a Carbon instance by default layouts.
//
// Note: it doesn't support parsing timestamp string.
func Parse(value string, timezone ...string) *Carbon {
	if value == "" {
		return &Carbon{isEmpty: true}
	}

	switch value {
	case "now":
		return Now(timezone...)
	case "yesterday":
		return Yesterday(timezone...)
	case "tomorrow":
		return Tomorrow(timezone...)
	}

	loc, err := parseTimezone(timezone...)
	if err != nil {
		return &Carbon{Error: err}
	}

	c := NewCarbon().SetLocation(loc)
	// RFC 3339 timestamps cannot match the earlier, space-separated
	// date and time layouts. Avoid constructing errors for those layouts.
	if len(value) >= len("2006-01-02T15:04:05Z") && value[10] == 'T' {
		if tt, err := time.ParseInLocation(RFC3339Layout, value, loc); err == nil {
			c.time = tt
			c.currentLayout = RFC3339Layout
			return c
		}
	}
	for _, layout := range defaultLayouts {
		if tt, err := parseInLocation(layout, value, loc); err == nil {
			c.time = tt
			c.currentLayout = layout
			return c
		}
	}
	c.Error = ErrFailedParse(value)
	return c
}

// ParseByLayout parses a time string as a Carbon instance by a confirmed layout.
//
// Note: it doesn't support parsing timestamp string.
func ParseByLayout(value, layout string, timezone ...string) *Carbon {
	if value == "" {
		return &Carbon{isEmpty: true}
	}
	if layout == "" {
		return &Carbon{Error: ErrEmptyLayout()}
	}

	loc, err := parseTimezone(timezone...)
	if err != nil {
		return &Carbon{Error: err}
	}

	tt, err := parseInLocation(layout, value, loc)
	if err != nil {
		return &Carbon{Error: fmt.Errorf("%v: %w", ErrMismatchedLayout(value, layout), err)}
	}

	c := NewCarbon()
	c.loc = loc
	c.time = tt
	c.currentLayout = layout
	return c
}

// ParseByFormat parses a time string as a Carbon instance by a confirmed format.
//
// Note: If the letter used conflicts with the format sign, please use the escape character "\" to escape the letter
func ParseByFormat(value, format string, timezone ...string) *Carbon {
	if value == "" {
		return &Carbon{isEmpty: true}
	}
	if format == "" {
		return &Carbon{Error: ErrEmptyFormat()}
	}
	loc, err := parseTimezone(timezone...)
	if err != nil {
		return &Carbon{Error: err}
	}

	layout := format2layout(format)
	tt, err := parseInLocation(layout, value, loc)
	if err != nil {
		return &Carbon{Error: fmt.Errorf("%v: %w", ErrMismatchedFormat(value, format), err)}
	}

	c := NewCarbon()
	c.loc = loc
	c.time = tt
	c.currentLayout = layout
	return c
}

// ParseByLayouts parses a time string as a Carbon instance by multiple fuzzy layouts.
//
// Note: it doesn't support parsing timestamp string.
func ParseByLayouts(value string, layouts []string, timezone ...string) *Carbon {
	if value == "" {
		return &Carbon{isEmpty: true}
	}
	if len(layouts) == 0 {
		return &Carbon{Error: ErrEmptyLayout()}
	}

	loc, err := parseTimezone(timezone...)
	if err != nil {
		return &Carbon{Error: err}
	}

	c := NewCarbon().SetLocation(loc)
	for _, layout := range layouts {
		if tt, err := parseInLocation(layout, value, loc); err == nil {
			c.time = tt
			c.currentLayout = layout
			return c
		}
	}
	c.Error = ErrFailedParse(value)
	return c
}

// ParseByFormats parses a time string as a Carbon instance by multiple fuzzy formats.
//
// Note: it doesn't support parsing timestamp string.
func ParseByFormats(value string, formats []string, timezone ...string) *Carbon {
	if value == "" {
		return &Carbon{isEmpty: true}
	}
	if len(formats) == 0 {
		return &Carbon{Error: ErrEmptyFormat()}
	}

	loc, err := parseTimezone(timezone...)
	if err != nil {
		return &Carbon{Error: err}
	}

	c := NewCarbon().SetLocation(loc)
	for _, format := range formats {
		layout := format2layout(format)
		if tt, err := parseInLocation(layout, value, loc); err == nil {
			c.time = tt
			c.currentLayout = layout
			return c
		}
	}
	c.Error = ErrFailedParse(value)
	return c
}
