package calc

import (
	"fmt"
	"math"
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
	arr := suncalc.GetTimes(solarNoon(date, lon), lat, lon)
	for key, val := range arr {
		calc.Sun[sunKey(toSnakeCase(string(key)))] = toLocalTime(val.Value)
	}
	res2 := suncalc.GetMoonTimes(date, calc.Location.Lat, calc.Location.Lon, false)
	calc.Moon["rise"] = toLocalTime(res2.Rise)
	calc.Moon["set"] = toLocalTime(res2.Set)
	calc.Day.Length = calc.Sun["set"].Sub(calc.Sun["rise"])

	hours := math.Floor(calc.Day.Length.Hours())
	minutes := math.Floor(calc.Day.Length.Minutes() - (hours * 60.0))
	calc.Day.LengthHR = fmt.Sprintf("%2dh %2dm", int(hours), int(minutes))
	return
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
