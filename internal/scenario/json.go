package scenario

import (
	"bytes"
	"encoding/json"
)

// JSON is the canonical encoding of the report: encoding/json with a two-space
// indent and a trailing newline, struct fields in declaration order, map keys
// sorted, no HTML escaping.
func (r *Report) JSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
