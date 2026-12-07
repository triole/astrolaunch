package calc

import (
	"fmt"
	"strings"
	"time"
)

func (calc Calc) GetTime(ra string) (time.Time, error) {
	arr := strings.Split(ra, ".")
	if len(arr) != 2 {
		return time.Time{}, fmt.Errorf(
			"invalid astro event %q, expected <sun|moon>.<event>", ra,
		)
	}

	cond := strings.ToLower(arr[0])
	var tim time.Time
	var ok bool
	switch cond {
	case "sun":
		tim, ok = calc.Sun[arr[1]]
	case "moon":
		tim, ok = calc.Moon[arr[1]]
	default:
		return time.Time{}, fmt.Errorf(
			"unknown astro source %q, expected sun or moon", arr[0],
		)
	}

	if !ok {
		return time.Time{}, fmt.Errorf(
			"unknown astro event %q for %s", arr[1], cond,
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
