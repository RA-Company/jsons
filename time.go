package jsons

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

var timeLayouts = []string{
	time.RFC3339,              // 2025-09-09T13:20:25Z или с оффсетом
	"2006-01-02T15:04:05 MST", // 2025-09-09T13:20:25 UTC
	"2006-01-02 15:04:05",     // 2025-09-09 13:20:25
	"2006-01-02T15:04:05",     // 2025-09-09T13:20:25
}

// Time is a wrapper around time. Time that supports null values and multiple JSON formats.
type Time struct {
	time.Time
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// It supports multiple time formats and null values.
//
// Parameters:
//   - data: JSON data to unmarshal.
//
// Returns:
//   - error: An error if unmarshaling fails, otherwise nil.
func (dst *Time) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "" || s == "null" {
		dst.Time = time.Time{}
		return nil
	}

	if strings.HasSuffix(s, " UTC") {
		if tt, err := time.Parse("2006-01-02T15:04:05 MST", s); err == nil {
			dst.Time = tt
			return nil
		}
		s = strings.TrimSuffix(s, " UTC") + "Z"
	}

	for _, layout := range timeLayouts {
		if tt, err := time.Parse(layout, s); err == nil {
			dst.Time = tt
			return nil
		}
	}

	return fmt.Errorf("unsupported time format: %q", s)
}

// MarshalJSON implements the json.Marshaler interface.
// It returns "null" if the time is not present.
//
// Returns:
//   - []byte: JSON representation of the time.
//   - error: An error if marshaling fails, otherwise nil.
func (dst *Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(dst.Format(time.RFC3339Nano))
}
