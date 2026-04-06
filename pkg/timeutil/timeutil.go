package timeutil

import (
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

func ParseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, fmt.Errorf("date is required")
	}

	if parsed, err := time.Parse(dateLayout, value); err == nil {
		return parsed.UTC(), nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse date: %w", err)
	}

	return parsed.UTC(), nil
}

func ParseOptionalDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := ParseDate(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func ParseRFC3339(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp: %w", err)
	}

	return parsed.UTC(), nil
}

func ParseOptionalRFC3339(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := ParseRFC3339(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
