package parsing

import (
	"encoding/json"
	"math"
	"time"
)

// CimTimeDuration is a custom time type that embeds the time.Duration type.
// It is designed to handle the unmarshalling of CimInstance time-span json blocks.
type CimTimeDuration struct {
	time.Duration
}

// cimTimeDurationObject is a struct that represents the unmarshalled
// json of a CimInstance time duration object.
// It is used to do the initial unmarshalling of the json block.
type cimTimeDurationObject struct {
	Days         int32 `json:"Days"`
	Hours        int32 `json:"Hours"`
	Minutes      int32 `json:"Minutes"`
	Seconds      int32 `json:"Seconds"`
	MilliSeconds int32 `json:"Milliseconds"`
}

// UnmarshalJSON implements the json.Unmarshaler interface for the CimTimeDuration type.
// It parses a JSON-encoded CimInstance time duration JSON block and converts it into a CimTimeDuration object.
func (t *CimTimeDuration) UnmarshalJSON(b []byte) error {
	var d cimTimeDurationObject

	// Unmarshal the json block into the cimTimeDurationObject struct.
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}

	// Sum up in milliseconds, the int32 fields can't overflow int64 that way.
	ms := int64(d.Days)*24*60*60*1000 +
		int64(d.Hours)*60*60*1000 +
		int64(d.Minutes)*60*1000 +
		int64(d.Seconds)*1000 +
		int64(d.MilliSeconds)

	// Saturate, [TimeSpan]::MaxValue is far longer than the longest time.Duration.
	var duration time.Duration
	switch {
	case ms > math.MaxInt64/int64(time.Millisecond):
		duration = math.MaxInt64
	case ms < math.MinInt64/int64(time.Millisecond):
		duration = math.MinInt64
	default:
		duration = time.Duration(ms) * time.Millisecond
	}

	// Set the time.Duration object to the CimTimeDuration object.
	t.Duration = duration

	return nil
}
