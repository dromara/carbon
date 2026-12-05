package carbon

import "encoding/json"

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
