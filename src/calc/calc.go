package calc

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidSelector marks malformed or unknown astro event selectors.
var ErrInvalidSelector = errors.New("invalid astro event selector")

// ParseSelector splits an astro selector into its source and event key. It
// validates the selector shape and source, but not whether the event exists
// for a particular date or location.
func ParseSelector(ra string) (source, event string, err error) {
	arr := strings.Split(ra, ".")
	if len(arr) != 2 {
		return "", "", fmt.Errorf(
			"invalid astro event %q, expected <sun|moon>.<event>: %w", ra, ErrInvalidSelector,
		)
	}

	source = strings.ToLower(arr[0])
	switch source {
	case "sun", "moon":
	default:
		return "", "", fmt.Errorf(
			"unknown astro source %q, expected sun or moon: %w", arr[0], ErrInvalidSelector,
		)
	}
	if arr[1] == "" {
		return "", "", fmt.Errorf(
			"invalid astro event %q, empty event name: %w", ra, ErrInvalidSelector,
		)
	}
	return source, arr[1], nil
}

func (calc Calc) GetTime(ra string) (time.Time, error) {
	cond, event, err := ParseSelector(ra)
	if err != nil {
		return time.Time{}, err
	}

	var tim time.Time
	var ok bool
	switch cond {
	case "sun":
		tim, ok = calc.Sun[event]
	case "moon":
		tim, ok = calc.Moon[event]
	}

	if !ok {
		return time.Time{}, fmt.Errorf(
			"unknown astro event %q for %s: %w", event, cond, ErrInvalidSelector,
		)
	}
	if tim.IsZero() {
		return time.Time{}, fmt.Errorf(
			"astro event %q is not available for this date and location", ra,
		)
	}
	return toLocalTime(tim), nil
}

func toLocalTime(inp time.Time) time.Time {
	return inp.In(time.Local)
}
