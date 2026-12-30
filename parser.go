package carbon

import (
	"fmt"
	"strings"
	"time"
)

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
			if tt.Nanosecond() != 0 {
				c.currentLayout = RFC3339NanoLayout
			}
			return c
		}
	}
	for _, layout := range defaultLayouts {
		if tt, err := time.ParseInLocation(layout, value, loc); err == nil {
			c.time = tt
			if tt.Nanosecond() != 0 {
				layout = layoutWithFraction(layout)
			}
			c.currentLayout = layout
			return c
		}
	}
	c.Error = ErrFailedParse(value)
	return c
}

// Go accepts a fraction after seconds even when the layout omits it, and
// accepts more digits than a run of 9s specifies. Keep the full precision
// when String uses the inferred layout. Trailing zeros are still omitted.
func layoutWithFraction(layout string) string {
	if before, after, ok := strings.Cut(layout, ".999"); ok {
		return before + ".999999999" + strings.TrimLeft(after, "9")
	}
	// The default layouts use either 05 or :5 for seconds.
	if before, after, ok := strings.Cut(layout, "05"); ok {
		return before + "05.999999999" + after
	}
	return strings.Replace(layout, ":5", ":5.999999999", 1)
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

	tt, err := time.ParseInLocation(layout, value, loc)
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
	tt, err := time.ParseInLocation(layout, value, loc)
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
		if tt, err := time.ParseInLocation(layout, value, loc); err == nil {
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
		if tt, err := time.ParseInLocation(layout, value, loc); err == nil {
			c.time = tt
			c.currentLayout = layout
			return c
		}
	}
	c.Error = ErrFailedParse(value)
	return c
}
