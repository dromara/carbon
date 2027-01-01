package carbon

import (
	"database/sql/driver"
)

// scanSource normalizes *time.Time so each scanner handles a typed nil
// through the same path as SQL NULL.
func scanSource(src any) any {
	if t, ok := src.(*StdTime); ok {
		if t == nil {
			return nil
		}
		return *t
	}
	return src
}

// Scan implements "driver.Scanner" interface for Carbon struct.
func (c *Carbon) Scan(src any) error {
	switch v := scanSource(src).(type) {
	case nil:
		*c = *NewCarbon()
		return nil
	case []byte:
		*c = *Parse(string(v))
	case string:
		*c = *Parse(v)
	case StdTime:
		*c = *CreateFromStdTime(v)
	default:
		return ErrFailedScan(v)
	}
	return c.Error
}

// Value implements "driver.Valuer" interface for Carbon struct.
func (c Carbon) Value() (driver.Value, error) {
	if c.IsNil() || c.IsZero() || c.IsEmpty() {
		return nil, nil
	}
	if c.HasError() {
		return nil, c.Error
	}
	return c.StdTime(), nil
}

// MarshalJSON implements "json.Marshaler" interface for Carbon struct.
func (c Carbon) MarshalJSON() ([]byte, error) {
	if c.IsNil() || c.IsZero() || c.IsEmpty() {
		return []byte(`null`), nil
	}
	if c.HasError() {
		return []byte(`null`), c.Error
	}
	return marshalJSON(c.Layout(DefaultLayout))
}

// UnmarshalJSON implements "json.Unmarshaler" interface for Carbon struct.
func (c *Carbon) UnmarshalJSON(src []byte) error {
	v, err := unmarshalJSON(src)
	if err != nil {
		return err
	}
	if v == "" || v == "null" {
		*c = Carbon{isEmpty: true}
		return nil
	}
	*c = *parseJSONLayout(v, DefaultLayout)
	return c.Error
}

// String implements "Stringer" interface for Carbon struct.
func (c *Carbon) String() string {
	if c.IsInvalid() {
		return ""
	}
	return c.Layout(c.currentLayout)
}
