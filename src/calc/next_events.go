package calc

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sixdouglas/suncalc"
)

// fillNextEvents replaces absent events with their next upcoming occurrence, so
// every valid selector is present in a calculation.
func fillNextEvents(c *Calc, now time.Time) {
	fillNextSun(c, now)
	fillNextMoonRiseSet(c, now)
	fillNextMoonCulminations(c, now)
	fillNextPhases(c, now)
	fillNextMoonNodes(c, now)
	fillNextMoonDeclination(c, now)
	fillNextApsides(c, now)
	fillNextLibration(c, now)
	fillNextEclipses(c, now)
	fillNextSolarEclipses(c, now)
}

// fillNextSun scans forward until every absent sun event has occurred. A full
// year covers polar day and polar night boundaries.
func fillNextSun(c *Calc, now time.Time) {
	missing := make(map[string]struct{}, len(validSunEvents))
	for key := range validSunEvents {
		if strings.HasPrefix(key, "eclipse_") {
			continue
		}
		if _, ok := c.Sun[key]; !ok {
			missing[key] = struct{}{}
		}
	}
	if len(missing) == 0 {
		return
	}

	for offset := 0; offset <= 400 && len(missing) > 0; offset++ {
		day := c.dayStart.AddDate(0, 0, offset)
		events := sunEventsForDay(day, c.Location.Lat, c.Location.Lon)
		for key := range missing {
			at, ok := events[key]
			if ok && at.After(now) {
				c.Sun[key] = at
				delete(missing, key)
			}
		}
	}
}

// fillNextMoonRiseSet scans forward for moonrise and moonset when they do not
// occur on the calculated day.
func fillNextMoonRiseSet(c *Calc, now time.Time) {
	missingRise := hasKey(c.Moon, "rise") == false
	missingSet := hasKey(c.Moon, "set") == false
	if !missingRise && !missingSet {
		return
	}

	for offset := 0; offset <= 400 && (missingRise || missingSet); offset++ {
		day := c.dayStart.AddDate(0, 0, offset)
		times := suncalc.GetMoonTimes(day, c.Location.Lat, c.Location.Lon, false)
		if missingRise && !times.Rise.IsZero() && times.Rise.After(now) {
			c.Moon["rise"] = toLocalTime(times.Rise)
			missingRise = false
		}
		if missingSet && !times.Set.IsZero() && times.Set.After(now) {
			c.Moon["set"] = toLocalTime(times.Set)
			missingSet = false
		}
	}
}

// fillNextMoonCulminations finds the next upper or lower culmination when the
// daily window happened to miss it.
func fillNextMoonCulminations(c *Calc, now time.Time) {
	missingTransit := !hasKey(c.Moon, "transit")
	missingNadir := !hasKey(c.Moon, "nadir")
	if !missingTransit && !missingNadir {
		return
	}

	for offset := 0; offset <= 40 && (missingTransit || missingNadir); offset++ {
		day := c.dayStart.AddDate(0, 0, offset)
		transit, nadir := moonCulminations(day, c.Location.Lat, c.Location.Lon)
		if missingTransit && !transit.IsZero() && transit.After(now) {
			c.Moon["transit"] = toLocalTime(transit)
			missingTransit = false
		}
		if missingNadir && !nadir.IsZero() && nadir.After(now) {
			c.Moon["nadir"] = toLocalTime(nadir)
			missingNadir = false
		}
	}
}

// fillNextMoonNodes finds the next ascending or descending node crossing.
func fillNextMoonNodes(c *Calc, now time.Time) {
	missingNorth := !hasKey(c.Moon, "node_north")
	missingSouth := !hasKey(c.Moon, "node_south")
	if !missingNorth && !missingSouth {
		return
	}

	const step = 6 * time.Hour
	const horizon = 45 * 24 * time.Hour
	previousTime, previous := now, lunarLatitude(now)
	for at := now.Add(step); at.Sub(now) <= horizon && (missingNorth || missingSouth); at = at.Add(step) {
		latitude := lunarLatitude(at)
		if missingNorth && previous < 0 && latitude >= 0 {
			c.Moon["node_north"] = toLocalTime(refineLatitudeCrossing(previousTime, at))
			missingNorth = false
		}
		if missingSouth && previous > 0 && latitude <= 0 {
			c.Moon["node_south"] = toLocalTime(refineLatitudeCrossing(previousTime, at))
			missingSouth = false
		}
		previousTime, previous = at, latitude
	}
}

// fillNextMoonDeclination finds the next declination maximum or minimum.
func fillNextMoonDeclination(c *Calc, now time.Time) {
	if !hasKey(c.Moon, "declination_max") {
		if at, ok := nextValueExtreme(now, 45*24*time.Hour, lunarDeclination, false); ok {
			c.Moon["declination_max"] = toLocalTime(at)
		}
	}
	if !hasKey(c.Moon, "declination_min") {
		if at, ok := nextValueExtreme(now, 45*24*time.Hour, lunarDeclination, true); ok {
			c.Moon["declination_min"] = toLocalTime(at)
		}
	}
}

// fillNextPhases finds the next occurrence of each missing principal phase.
func fillNextPhases(c *Calc, now time.Time) {
	for _, phase := range moonPhaseTargets {
		if hasKey(c.Moon, phase.key) {
			continue
		}
		at, ok := angleCrossing(now, now.Add(45*24*time.Hour), phase.angle, moonElongation)
		if ok {
			c.Moon[phase.key] = toLocalTime(at)
		}
	}
}

// fillNextApsides finds the next perigee or apogee when it is not on the day.
func fillNextApsides(c *Calc, now time.Time) {
	distance := func(at time.Time) float64 {
		_, _, value := lunarPosition(at)
		return value
	}
	if !hasKey(c.Moon, "perigee") {
		if at, ok := nextValueExtreme(now, 45*24*time.Hour, distance, true); ok {
			c.Moon["perigee"] = toLocalTime(at)
		}
	}
	if !hasKey(c.Moon, "apogee") {
		if at, ok := nextValueExtreme(now, 45*24*time.Hour, distance, false); ok {
			c.Moon["apogee"] = toLocalTime(at)
		}
	}
}

// fillNextLibration finds the next maximum or minimum of each libration angle.
func fillNextLibration(c *Calc, now time.Time) {
	targets := []struct {
		key     string
		value   func(time.Time) float64
		minimum bool
	}{
		{
			key: "libration_longitude_max",
			value: func(at time.Time) float64 {
				longitude, _ := moonLibration(at)
				return longitude
			},
		},
		{
			key: "libration_longitude_min", minimum: true,
			value: func(at time.Time) float64 {
				longitude, _ := moonLibration(at)
				return longitude
			},
		},
		{
			key: "libration_latitude_max",
			value: func(at time.Time) float64 {
				_, latitude := moonLibration(at)
				return latitude
			},
		},
		{
			key: "libration_latitude_min", minimum: true,
			value: func(at time.Time) float64 {
				_, latitude := moonLibration(at)
				return latitude
			},
		},
	}
	for _, target := range targets {
		if hasKey(c.Moon, target.key) {
			continue
		}
		if at, ok := nextValueExtreme(now, 45*24*time.Hour, target.value, target.minimum); ok {
			c.Moon[target.key] = toLocalTime(at)
		}
	}
}

// nextValueExtreme scans forward from after for the first local minimum or
// maximum of value.
func nextValueExtreme(
	after time.Time, horizon time.Duration, value func(time.Time) float64, minimum bool,
) (time.Time, bool) {
	const step = 6 * time.Hour

	prevT, prev := after, value(after)
	curT, cur := after.Add(step), value(after.Add(step))
	for nextT := curT.Add(step); nextT.Sub(after) <= horizon; nextT = nextT.Add(step) {
		next := value(nextT)
		if minimum && cur < prev && cur <= next {
			return refineValueExtreme(prevT, nextT, value, true), true
		}
		if !minimum && cur > prev && cur >= next {
			return refineValueExtreme(prevT, nextT, value, false), true
		}
		prevT, prev, curT, cur = curT, cur, nextT, next
	}
	return time.Time{}, false
}

func hasKey(events map[string]time.Time, key string) bool {
	_, ok := events[key]
	return ok
}

// eclipseTimeline caches lunar eclipse contacts over a multi-year range, since
// they are global and expensive to rediscover for every calculation.
var eclipseTimeline struct {
	sync.Mutex
	from, to time.Time
	events   map[string][]time.Time
}

// fillNextEclipses replaces missing eclipse contacts with the next occurrence
// of the same contact.
func fillNextEclipses(c *Calc, now time.Time) {
	missing := make([]string, 0, 7)
	for key := range validMoonEvents {
		if strings.HasPrefix(key, "eclipse_") && !hasKey(c.Moon, key) {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return
	}

	next := nextEclipseEvents(now, missing)
	for key, at := range next {
		c.Moon[key] = at
	}
}

// nextEclipseEvents returns the next occurrence of each requested contact.
func nextEclipseEvents(now time.Time, keys []string) map[string]time.Time {
	eclipseTimeline.Lock()
	defer eclipseTimeline.Unlock()

	if eclipseTimeline.events == nil ||
		now.Before(eclipseTimeline.from) ||
		now.After(eclipseTimeline.to) {
		buildEclipseTimeline(now)
	}

	next := make(map[string]time.Time, len(keys))
	for _, key := range keys {
		for _, at := range eclipseTimeline.events[key] {
			if at.After(now) {
				next[key] = toLocalTime(at)
				break
			}
		}
	}
	return next
}

// buildEclipseTimeline scans full moons for eclipses over a range around now.
// The caller holds the cache lock.
func buildEclipseTimeline(now time.Time) {
	from := time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(now.Year()+12, 1, 1, 0, 0, 0, 0, time.UTC)

	events := make(map[string][]time.Time)
	cursor := from
	for {
		fullMoon, ok := angleCrossing(cursor, cursor.Add(35*24*time.Hour), 180, moonElongation)
		if !ok || fullMoon.After(to) {
			break
		}
		for key, at := range lunarEclipseContacts(fullMoon) {
			if !at.Before(from) && at.Before(to) {
				events[key] = append(events[key], at)
			}
		}
		cursor = fullMoon.Add(24 * time.Hour)
	}
	for key := range events {
		sort.Slice(events[key], func(i, j int) bool {
			return events[key][i].Before(events[key][j])
		})
	}

	eclipseTimeline.from = from
	eclipseTimeline.to = to
	eclipseTimeline.events = events
}
