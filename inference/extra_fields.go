package inference

import (
	"encoding/json"
	"slices"
)

// withExtra writes named as a JSON object with the extra fields added; a named field that is set wins over an extra
// field of the same name, and the reserved fields (chosen by the method called) are never taken from extra.
func withExtra(named any, extra map[string]any, reserved ...string) ([]byte, error) {
	data, err := json.Marshal(named)
	if err != nil || len(extra) == 0 {
		return data, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for name, value := range extra {
		if _, set := fields[name]; set || slices.Contains(reserved, name) {
			continue
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		fields[name] = raw
	}
	return json.Marshal(fields)
}
