package calc

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/sixdouglas/suncalc"
)

// blueHourAngle is the solar altitude that separates blue hour from golden
// hour. suncalc's golden hour keys end at +6 degrees, so the -4 degree crossing
// fills the gap between golden hour and civil twilight.
const blueHourAngle = -4.0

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
	transit, nadir := moonCulminations(date, lat, lon)
	if !transit.IsZero() {
		calc.Moon["transit"] = toLocalTime(transit)
	}
	if !nadir.IsZero() {
		calc.Moon["nadir"] = toLocalTime(nadir)
	}

	// Blue hour is the interval between -4 and -6 degrees of solar altitude. The
	// -6 degree ends already exist as dusk and dawn; these are the -4 degree
	// boundaries, named like suncalc's golden hour keys: blue_hour starts the
	// evening window, blue_hour_end ends the morning one.
	noonTime := arr[suncalc.SolarNoon].Value
	nadirTime := arr[suncalc.Nadir].Value
	if !noonTime.IsZero() && !nadirTime.IsZero() {
		if at, ok := sunCrossing(nadirTime, noonTime, lat, lon, blueHourAngle); ok {
			calc.Sun["blue_hour_end"] = toLocalTime(at)
		}
		if at, ok := sunCrossing(noonTime, nadirTime.Add(24*time.Hour), lat, lon, blueHourAngle); ok {
			calc.Sun["blue_hour"] = toLocalTime(at)
		}
	}
	calc.Day.Length, calc.Day.LengthHR = dayLength(calc.Sun, noon, lat, lon)
	return
}

// sunCrossing returns the instant between lo and hi where the sun's altitude
// crosses angleDeg. It reports false when both ends are on the same side, for
// example when the sun never reaches that angle on this date and location.
func sunCrossing(lo, hi time.Time, lat, lon, angleDeg float64) (time.Time, bool) {
	target := angleDeg * math.Pi / 180
	altitude := func(at time.Time) float64 {
		return suncalc.GetPosition(at, lat, lon).Altitude
	}

	flo := altitude(lo) - target
	fhi := altitude(hi) - target
	if flo == 0 {
		return lo, true
	}
	if fhi == 0 {
		return hi, true
	}
	if (flo < 0) == (fhi < 0) {
		return time.Time{}, false
	}

	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		fmid := altitude(mid) - target
		if (fmid < 0) == (flo < 0) {
			lo, flo = mid, fmid
		} else {
			hi = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2), true
}

// moonCulminations returns the moon's upper and lower culmination in the
// calendar day of date: its highest and lowest altitude. Both extremes exist
// even when the moon stays above or below the horizon all day, unlike rise and
// set. Sampling is bounded by the day, so an extremum outside it is not
// reported.
func moonCulminations(date time.Time, lat, lon float64) (transit, nadir time.Time) {
	const step = 10 * time.Minute

	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(24 * time.Hour)
	altitude := func(at time.Time) float64 {
		return suncalc.GetMoonPosition(at, lat, lon).Altitude
	}

	// One extra step on each side lets an extremum close to midnight be
	// bracketed; results outside the day are discarded below.
	prevT, prev := start.Add(-step), altitude(start.Add(-step))
	curT, cur := start, altitude(start)
	for nextT := curT.Add(step); !nextT.After(end.Add(step)); nextT = nextT.Add(step) {
		next := altitude(nextT)
		switch {
		case transit.IsZero() && cur > prev && cur >= next:
			if at := refineMoonExtreme(prevT, nextT, altitude, true); !at.Before(start) && !at.After(end) {
				transit = at
			}
		case nadir.IsZero() && cur < prev && cur <= next:
			if at := refineMoonExtreme(prevT, nextT, altitude, false); !at.Before(start) && !at.After(end) {
				nadir = at
			}
		}
		prevT, prev, curT, cur = curT, cur, nextT, next
	}
	return transit, nadir
}

// refineMoonExtreme narrows a bracketed altitude extremum down to a second.
func refineMoonExtreme(
	lo, hi time.Time, altitude func(time.Time) float64, maximum bool,
) time.Time {
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		left, right := lo.Add(third), hi.Add(-third)
		leftAlt, rightAlt := altitude(left), altitude(right)
		better := leftAlt > rightAlt
		if !maximum {
			better = leftAlt < rightAlt
		}
		if better {
			hi = right
		} else {
			lo = left
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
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
