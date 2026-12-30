package parsing

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// DotnetTime is a custom time type that embeds the time.Time type. It is designed to handle
// the unmarshalling of dotnet JSON datetime strings in the format "\"/Date(timestamp)/\""
// when used as a field in a struct that is being unmarshalled from JSON.
// Valid is false when the JSON value was null or an empty string.
type DotnetTime struct {
	time.Time
	Valid bool
}

var dotnetTimeRegexp = regexp.MustCompile(`^"\\/Date\((\d+)\)\\/"$`)

// UnmarshalJSON implements the json.Unmarshaler interface for the DotnetTime type.
// It parses a JSON-encoded dotnet JSON datetime string and converts it into a DotnetTime object.
// The input byte slice is expected to represent a dotnet JSON datetime string in the format "\"/Date(timestamp)/\"".
func (t *DotnetTime) UnmarshalJSON(b []byte) error {
	// Preserve null and empty values as not set, like in the main JSON package.
	if string(b) == "null" || string(b) == `""` {
		*t = DotnetTime{}
		return nil
	}

	// Check for valid dotnet timestring
	match := dotnetTimeRegexp.FindSubmatch(b)
	if match == nil {
		return fmt.Errorf("parsing.UnmarshalJSON(DotnetTime): input string is not a dotnet JSON datetime: %s", string(b))
	}

	// ParseInt, millisecond timestamps overflow int on 32-bit platforms.
	i, err := strconv.ParseInt(string(match[1]), 10, 64)
	if err != nil {
		return fmt.Errorf("parsing.UnmarshalJSON(DotnetTime): %w", err)
	}
	seconds := i / 1000

	// Unmarshal unix time into DotnetTime object
	unixTime := time.Unix(seconds, 0).UTC()
	*t = DotnetTime{Time: unixTime, Valid: true}

	return nil
}

// TimePtr returns a pointer to the parsed time, or nil if the JSON value was not set.
func (t DotnetTime) TimePtr() *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}
