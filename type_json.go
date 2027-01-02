package carbon

import (
	"encoding/json"
	"strconv"
)

// parseJSONLayout mirrors Layout for the four Unix timestamp layouts, which
// are not time.Parse layouts. Other numeric layouts (e.g. "2006") are dates.
func parseJSONLayout(value, layout string) *Carbon {
	var create func(int64, ...string) *Carbon
	switch layout {
	case TimestampLayout:
		create = CreateFromTimestamp
	case TimestampMilliLayout:
		create = CreateFromTimestampMilli
	case TimestampMicroLayout:
		create = CreateFromTimestampMicro
	case TimestampNanoLayout:
		create = CreateFromTimestampNano
	default:
		return ParseByLayout(value, layout)
	}
	ts, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return &Carbon{Error: ErrInvalidTimestamp(value)}
	}
	return create(ts).SetLayout(layout)
}

// marshalJSON keeps plain date strings on the allocation-light path.
func marshalJSON(value string) ([]byte, error) {
	if !isPlainJSONString(value) {
		return json.Marshal(value)
	}
	b := make([]byte, 0, len(value)+2)
	b = append(b, '"')
	b = append(b, value...)
	b = append(b, '"')
	return b, nil
}

// unmarshalJSON decodes escapes before passing strings to the time parsers.
func unmarshalJSON(src []byte) (string, error) {
	if len(src) == 0 || src[0] != '"' {
		// Keep unquoted inputs for layouts such as "2006".
		return string(src), nil
	}
	if len(src) >= 2 && src[len(src)-1] == '"' {
		value := string(src[1 : len(src)-1])
		if isPlainJSONString(value) {
			return value, nil
		}
	}
	var value string
	err := json.Unmarshal(src, &value)
	return value, err
}

func isPlainJSONString(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c < 0x20 || c >= 0x80 {
			return false
		}
		switch c {
		case '"', '\\', '<', '>', '&':
			return false
		}
	}
	return true
}
