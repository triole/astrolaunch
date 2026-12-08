package calc

import (
	"fmt"
	"strings"
	"time"

	"github.com/sixdouglas/suncalc"
)

// Init calculates astro events for the calendar date in now. Sun times are
// anchored near local solar noon so that western longitudes do not roll back
// to the previous day.
func Init(now time.Time, lat, lon float64) (calc Calc) {
	return initAt(now, now, lat, lon)
}

// InitAt calculates events for the calendar date in date and keeps now as the
// timestamp in the result. Live callers use it when the configured location
// has a different calendar date than the host.
func InitAt(now, date time.Time, lat, lon float64) (calc Calc) {
	return initAt(now, date, lat, lon)
}

func initAt(now, date time.Time, lat, lon float64) (calc Calc) {
	calc = newDataset()
	calc.Time.Time = now
	calc.Location.Lat = lat
	calc.Location.Lon = lon
	noon := solarNoon(date, lon)
	arr := suncalc.GetTimes(noon, lat, lon)
	for key, val := range arr {
		// A missing time means the event does not happen on this date and
		// location; leaving it out keeps the output free of sentinel values.
		if val.Value.IsZero() {
			continue
		}
		calc.Sun[sunKey(toSnakeCase(string(key)))] = toLocalTime(val.Value)
	}
	res2 := suncalc.GetMoonTimes(date, lat, lon, false)
	if !res2.Rise.IsZero() {
		calc.Moon["rise"] = toLocalTime(res2.Rise)
	}
	if !res2.Set.IsZero() {
		calc.Moon["set"] = toLocalTime(res2.Set)
	}
	calc.Day.Length, calc.Day.LengthHR = dayLength(calc.Sun, noon, lat, lon)
	return
}

// dayLength reports how long the sun stays above the horizon. Rise and set are
// absent when the sun never crosses the horizon, so the altitude at solar noon
// decides between polar day and polar night.
func dayLength(sun tSunLight, noon time.Time, lat, lon float64) (time.Duration, string) {
	rise, set := sun["rise"], sun["set"]
	var length time.Duration
	switch {
	case !rise.IsZero() && !set.IsZero():
		length = set.Sub(rise)
		if length < 0 {
			length = -length
		}
	case suncalc.GetPosition(noon, lat, lon).Altitude > 0:
		length = 24 * time.Hour
	}

	hours := int(length.Hours())
	minutes := int(length.Minutes()) % 60
	return length, fmt.Sprintf("%dh %02dm", hours, minutes)
}

// LocalDate returns a date anchor for the local solar calendar date at lon for
// the instant now. Keeping the approximate solar zone on the anchor makes both
// sun and moon calculations use the same calendar day.
func LocalDate(now time.Time, lon float64) time.Time {
	zone := time.FixedZone("solar", int(lon/15*3600))
	local := now.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
}

// solarNoon returns an instant near local solar noon for the calendar date of
// t. suncalc selects the solar day nearest the passed time, so passing UTC
// midnight would select the previous day for western longitudes.
func solarNoon(t time.Time, lon float64) time.Time {
	offset := time.Duration(-lon / 15 * float64(time.Hour))
	return time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, time.UTC).Add(offset)
}

func sunKey(key string) string {
	switch key {
	case "sunrise":
		return "rise"
	case "sunrise_end":
		return "rise_end"
	case "sunset":
		return "set"
	case "sunset_start":
		return "set_start"
	}
	return key
}

func toSnakeCase(s string) string {
	var result string
	for i, v := range s {
		if i > 0 && v >= 'A' && v <= 'Z' {
			result += "_"
		}
		result += string(v)
	}
	return strings.ToLower(result)
}
