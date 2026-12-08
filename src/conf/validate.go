package conf

import (
	"fmt"
	"math"
	"time"

	str2duration "github.com/xhit/go-str2duration/v2"
)

// ValidateLocation checks that the coordinates are finite and within range. The
// zero coordinates are a valid location (0, 0), not a marker for "unset".
func ValidateLocation(lat, lon float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return fmt.Errorf("latitude %v out of range [-90, 90]", lat)
	}
	if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return fmt.Errorf("longitude %v out of range [-180, 180]", lon)
	}
	return nil
}

// ParseRange parses a pre/post range value and rejects negative durations.
func ParseRange(label, value string) (time.Duration, error) {
	dur, err := str2duration.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s range %q: %w", label, value, err)
	}
	if dur < 0 {
		return 0, fmt.Errorf("%s range %q must not be negative", label, value)
	}
	return dur, nil
}

// ValidateRange checks a pre/post range value.
func ValidateRange(label, value string) error {
	_, err := ParseRange(label, value)
	return err
}
