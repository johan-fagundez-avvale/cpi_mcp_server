package util

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Timestamp struct {
	time.Time
}

func (t Timestamp) String() string {
	if t.IsZero() {
		return ""
	}

	return t.Format(time.RFC3339)
}

func (t *Timestamp) UnmarshalJSON(b []byte) error {
	str := strings.Trim(string(b), `"`)
	if str == "null" || str == "" {
		return nil
	}

	// SAP OData might return escaped slashes in the JSON string (e.g. "\/Date(123)\/")
	str = strings.ReplaceAll(str, `\/`, `/`)

	// Handle SAP OData v2 date format: /Date(1774603928460)/
	if strings.HasPrefix(str, "/Date(") && strings.HasSuffix(str, ")/") {
		msStr := str[6 : len(str)-2]

		// Handle potential timezone offset like /Date(1774603928460+0200)/
		// We can safely ignore the offset because the millisecond value is typically already in UTC.
		if idx := strings.IndexAny(msStr, "+-"); idx > 0 {
			msStr = msStr[:idx]
		}

		ms, err := strconv.ParseInt(msStr, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse timestamp: %w", err)
		}

		t.Time = time.UnixMilli(ms)
		return nil
	}

	// Handle raw epoch milliseconds as a JSON number or string.
	if ms, err := strconv.ParseInt(str, 10, 64); err == nil {
		t.Time = time.UnixMilli(ms)
		return nil
	}

	// Fallback to standard parsing (e.g. RFC3339)
	parsedTime, err := time.Parse(time.RFC3339, str)
	if err != nil {
		return fmt.Errorf("failed to parse timestamp: %w", err)
	}

	t.Time = parsedTime
	return nil
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}

	output, err := json.Marshal(t.Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("failed to marshal timestamp: %w", err)
	}

	return output, nil
}

func parseEpochTimestamp(input string) (Timestamp, error) {
	timestamp, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return Timestamp{}, fmt.Errorf("failed to parse value as epoch timestamp: %w", err)
	}

	output := Timestamp{time.UnixMilli(timestamp).UTC()}

	return output, nil
}

func parseDateTimeTimestamp(input string) (Timestamp, error) {
	timestamp, err := time.Parse("2006-01-02T15:04:05.000", input)
	if err != nil {
		return Timestamp{}, fmt.Errorf("failed to parse value as datetime timestamp: %w", err)
	}

	output := Timestamp{timestamp.UTC()}

	return output, nil
}
