package conf

import (
	"errors"
	"fmt"
	"math"
	"time"

	"astrolaunch/src/calc"
	str2duration "github.com/xhit/go-str2duration/v2"
)

// ValidateLocation checks coordinates. Both zero values mean that no location
// is configured and are accepted.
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

func validateOperationValues(op Operation) error {
	selectors := op.Selectors()
	if len(selectors) == 0 {
		return errors.New("operation defines no at event")
	}
	for _, selector := range selectors {
		if _, _, err := calc.ParseSelector(selector); err != nil {
			return fmt.Errorf("invalid at selector %q: %w", selector, err)
		}
	}
	if len(op.Exec) == 0 {
		return errors.New("operation defines no exec commands")
	}
	for idx, cmd := range op.Exec {
		if len(cmd) == 0 {
			return fmt.Errorf("operation defines an empty exec command at index %d", idx)
		}
		if cmd[0] == "" {
			return fmt.Errorf("operation defines an empty executable at index %d", idx)
		}
	}
	if err := ValidateRange("pre", op.Range.Pre); err != nil {
		return err
	}
	if err := ValidateRange("post", op.Range.Post); err != nil {
		return err
	}
	return nil
}
