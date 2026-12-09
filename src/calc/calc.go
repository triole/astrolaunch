package calc

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrInvalidSelector marks malformed or unknown astro event selectors.
var ErrInvalidSelector = errors.New("invalid astro event selector")

// ErrEventUnavailable marks a valid event that has no time for the current
// date and location, for example an astronomical night in polar summer.
var ErrEventUnavailable = errors.New("astro event is not available")

// Keep these in sync with the keys produced by Init.
var validSunEvents = map[string]struct{}{
	"blue_hour": {}, "blue_hour_end": {},
	"dawn": {}, "dusk": {}, "golden_hour": {}, "golden_hour_end": {},
	"nadir": {}, "nautical_dawn": {}, "nautical_dusk": {}, "night": {},
	"night_end": {}, "rise": {}, "rise_end": {}, "set": {}, "set_start": {},
	"solar_noon": {},
}

var validMoonEvents = map[string]struct{}{
	"apogee": {}, "eclipse_maximum": {}, "eclipse_penumbral_end": {},
	"eclipse_penumbral_start": {}, "eclipse_total_end": {},
	"eclipse_total_start": {}, "eclipse_umbral_end": {},
	"eclipse_umbral_start": {}, "first_quarter": {},
	"full": {}, "last_quarter": {},
	"libration_latitude_max": {}, "libration_latitude_min": {},
	"libration_longitude_max": {}, "libration_longitude_min": {},
	"nadir": {}, "new": {}, "perigee": {}, "rise": {}, "set": {},
	"transit": {},
}

// validSeasonEvents holds the next upcoming instance of each seasonal type.
// Unlike sun and moon events they are always present.
var validSeasonEvents = map[string]struct{}{
	"aphelion": {}, "autumn_equinox": {},
	"cross_quarter_autumn": {}, "cross_quarter_spring": {},
	"cross_quarter_summer": {}, "cross_quarter_winter": {},
	"equinox": {}, "perihelion": {},
	"spring_equinox": {}, "summer_solstice": {}, "winter_solstice": {},
}

// EventSelectors returns every selector ParseSelector accepts, sorted. The list
// includes events that may have no time for a particular date and location,
// such as an astronomical night in summer or a sunrise in polar night.
func EventSelectors() []string {
	selectors := make([]string, 0, len(validSunEvents)+len(validMoonEvents)+len(validSeasonEvents))
	for key := range validSunEvents {
		selectors = append(selectors, "sun."+key)
	}
	for key := range validMoonEvents {
		selectors = append(selectors, "moon."+key)
	}
	for key := range validSeasonEvents {
		selectors = append(selectors, "season."+key)
	}
	sort.Strings(selectors)
	return selectors
}

// ParseSelector splits an astro selector into its source and event key. It
// validates the selector shape, source, and event key, but not whether the
// event is available for a particular date or location.
func ParseSelector(ra string) (source, event string, err error) {
	arr := strings.Split(ra, ".")
	if len(arr) != 2 {
		return "", "", fmt.Errorf(
			"invalid astro event %q, expected <sun|moon|season>.<event>: %w", ra, ErrInvalidSelector,
		)
	}

	source = strings.ToLower(arr[0])
	var valid map[string]struct{}
	switch source {
	case "sun":
		valid = validSunEvents
	case "moon":
		valid = validMoonEvents
	case "season":
		valid = validSeasonEvents
	default:
		return "", "", fmt.Errorf(
			"unknown astro source %q, expected sun, moon or season: %w", arr[0], ErrInvalidSelector,
		)
	}
	if arr[1] == "" {
		return "", "", fmt.Errorf(
			"invalid astro event %q, empty event name: %w", ra, ErrInvalidSelector,
		)
	}
	if _, ok := valid[arr[1]]; !ok {
		return "", "", fmt.Errorf(
			"unknown astro event %q for %s: %w", arr[1], source, ErrInvalidSelector,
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
	case "season":
		tim, ok = calc.Season[event]
	}

	// ParseSelector validated the name, so a missing entry has no time for this
	// date and location; an empty dataset gives the same answer.
	if !ok || tim.IsZero() {
		return time.Time{}, fmt.Errorf(
			"astro event %q is not available for this date and location: %w",
			ra, ErrEventUnavailable,
		)
	}
	return toLocalTime(tim), nil
}

func toLocalTime(inp time.Time) time.Time {
	return inp.In(time.Local)
}
