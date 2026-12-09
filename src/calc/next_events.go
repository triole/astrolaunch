package calc

import (
	"fmt"
	"math"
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

// nextEventCacheValue remembers a next occurrence and the instant from which
// it was computed. The value stays valid while now has not passed the cached
// event and has not moved before the computation point.
type nextEventCacheValue struct {
	at   time.Time
	from time.Time
}

const maxCachedNextEvents = 4096

var nextEventCache struct {
	sync.Mutex
	values map[string]nextEventCacheValue
}

func init() {
	nextEventCache.values = make(map[string]nextEventCacheValue)
}

func loadCachedNext(key string, now time.Time) (time.Time, bool) {
	nextEventCache.Lock()
	defer nextEventCache.Unlock()
	cached, ok := nextEventCache.values[key]
	if !ok || now.Before(cached.from) || !cached.at.After(now) {
		return time.Time{}, false
	}
	return cached.at, true
}

func storeCachedNext(key string, now, at time.Time) {
	nextEventCache.Lock()
	defer nextEventCache.Unlock()
	if _, exists := nextEventCache.values[key]; !exists && len(nextEventCache.values) >= maxCachedNextEvents {
		for victim := range nextEventCache.values {
			delete(nextEventCache.values, victim)
			break
		}
	}
	nextEventCache.values[key] = nextEventCacheValue{at: at, from: now}
}

func cachedNextEvent(key string, now time.Time, compute func() (time.Time, bool)) (time.Time, bool) {
	if at, ok := loadCachedNext(key, now); ok {
		return at, true
	}
	at, ok := compute()
	if !ok {
		return time.Time{}, false
	}
	storeCachedNext(key, now, at)
	return at, true
}

func locationCacheKey(scope, key string, lat, lon float64) string {
	return fmt.Sprintf("%s:%s:%.6f:%.6f", scope, key, lat, lon)
}

func sunCacheKey(key string, lat, lon float64) string {
	return locationCacheKey("sun", key, lat, lon)
}

func moonCacheKey(key string, lat, lon float64) string {
	return locationCacheKey("moon", key, lat, lon)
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

	for key := range missing {
		if at, ok := loadCachedNext(sunCacheKey(key, c.Location.Lat, c.Location.Lon), now); ok {
			c.Sun[key] = toLocalTime(at)
			delete(missing, key)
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
				storeCachedNext(sunCacheKey(key, c.Location.Lat, c.Location.Lon), now, at.UTC())
				delete(missing, key)
			}
		}
	}
	fillMissingSunCrossings(c, now, missing)
}

// sunCrossingTarget is one sun event expressed as an altitude crossing. Rising
// events happen while the sun's altitude increases through angle; setting
// events happen while it decreases through it.
type sunCrossingTarget struct {
	angle  float64
	rising bool
}

// sunCrossingTargets maps the non-eclipse sun events to their altitude
// crossings. suncalc's daily table cannot represent these events near the
// poles, where a threshold is crossed once or twice a year instead of daily.
var sunCrossingTargets = map[string]sunCrossingTarget{
	"rise":            {angle: -0.833, rising: true},
	"set":             {angle: -0.833, rising: false},
	"rise_end":        {angle: -0.3, rising: true},
	"set_start":       {angle: -0.3, rising: false},
	"dawn":            {angle: -6, rising: true},
	"dusk":            {angle: -6, rising: false},
	"nautical_dawn":   {angle: -12, rising: true},
	"nautical_dusk":   {angle: -12, rising: false},
	"night_end":       {angle: -18, rising: true},
	"night":           {angle: -18, rising: false},
	"golden_hour_end": {angle: 6, rising: true},
	"golden_hour":     {angle: 6, rising: false},
	"blue_hour_end":   {angle: blueHourAngle, rising: true},
	"blue_hour":       {angle: blueHourAngle, rising: false},
}

// sunCrossings returns the first crossing of every target in [start, end). A
// single timeline is scanned for all targets, and each crossing is refined to
// a second. Crossings outside the window are ignored.
func sunCrossings(
	start, end time.Time, lat, lon float64, targets map[string]sunCrossingTarget,
) map[string]time.Time {
	found, closest, closestAt := scanSunCrossings(start, end, sunScanStep, lat, lon, targets)
	for key, target := range targets {
		if _, ok := found[key]; ok {
			continue
		}
		// A very short near-tangent window can sit entirely between two coarse
		// samples. If the closest sample was near the threshold, rescan a small
		// neighborhood at one-second resolution instead of missing the event.
		if closest[key] > sunNearMissDegrees*radPerDegree || closestAt[key].IsZero() {
			continue
		}
		windowStart := closestAt[key].Add(-sunFineWindow)
		if windowStart.Before(start) {
			windowStart = start
		}
		windowEnd := closestAt[key].Add(sunFineWindow)
		if windowEnd.After(end) {
			windowEnd = end
		}
		if !windowEnd.After(windowStart) {
			continue
		}
		fine, _, _ := scanSunCrossings(
			windowStart, windowEnd, sunFineStep, lat, lon,
			map[string]sunCrossingTarget{key: target},
		)
		if at, ok := fine[key]; ok {
			found[key] = at
		}
	}
	return found
}

const (
	// sunScanStep is the coarse sampling interval.
	sunScanStep = 10 * time.Minute
	// A near miss within sunNearMissDegrees is rescanned over sunFineWindow at
	// sunFineStep, catching short near-tangent crossings without rescanning
	// the whole day.
	sunFineStep        = 10 * time.Second
	sunFineWindow      = 20 * time.Minute
	sunNearMissDegrees = 0.25
)

// scanSunCrossings scans one interval and returns the first crossing per
// target. It also reports the closest coarse sample for unresolved targets so
// sunCrossings can perform a local fine scan around a near miss.
func scanSunCrossings(
	start, end time.Time, step time.Duration, lat, lon float64,
	targets map[string]sunCrossingTarget,
) (map[string]time.Time, map[string]float64, map[string]time.Time) {
	found := make(map[string]time.Time, len(targets))
	closest := make(map[string]float64, len(targets))
	closestAt := make(map[string]time.Time, len(targets))
	if len(targets) == 0 || !end.After(start) || step <= 0 {
		return found, closest, closestAt
	}

	pending := make(map[string]sunCrossingTarget, len(targets))
	for key, target := range targets {
		pending[key] = target
		closest[key] = math.Inf(1)
	}

	altitude := func(at time.Time) float64 {
		return suncalc.GetPosition(at, lat, lon).Altitude
	}
	previousTime := start.Add(-step)
	previousAltitude := altitude(previousTime)
	for currentTime := start; currentTime.Before(end) && len(pending) > 0; currentTime = currentTime.Add(step) {
		currentAltitude := altitude(currentTime)
		for key, target := range pending {
			targetAltitude := target.angle * radPerDegree
			if distance := math.Abs(currentAltitude - targetAltitude); distance < closest[key] {
				closest[key] = distance
				closestAt[key] = currentTime
			}
			previous := previousAltitude - targetAltitude
			current := currentAltitude - targetAltitude
			crossed := (target.rising && previous < 0 && current >= 0) ||
				(!target.rising && previous > 0 && current <= 0)
			if !crossed {
				continue
			}
			at, ok := sunCrossing(previousTime, currentTime, lat, lon, target.angle)
			if ok && !at.Before(start) && at.Before(end) {
				found[key] = at
				delete(pending, key)
			}
		}
		previousTime, previousAltitude = currentTime, currentAltitude
	}
	return found, closest, closestAt
}

// fillMissingSunCrossings finds the next altitude crossing for sun events that
// the daily calculation left empty. It scans once over a two-year horizon, which is
// enough for every threshold to be crossed at every latitude, and refines the
// first crossing in the requested direction. This keeps the documented
// guarantee that every selector has a next occurrence even during polar day or
// night.
func fillMissingSunCrossings(c *Calc, now time.Time, missing map[string]struct{}) {
	if len(missing) == 0 {
		return
	}

	base := c.dayStart
	if base.IsZero() {
		base = now
	}
	for key := range missing {
		switch key {
		case "solar_noon", "nadir":
			cacheKey := sunCacheKey(key, c.Location.Lat, c.Location.Lon)
			at, ok := cachedNextEvent(cacheKey, now, func() (time.Time, bool) {
				at := solarNoon(base, c.Location.Lon)
				if key == "nadir" {
					at = at.Add(-12 * time.Hour)
				}
				for !at.After(now) {
					at = at.Add(24 * time.Hour)
				}
				return at.UTC(), true
			})
			if ok {
				c.Sun[key] = toLocalTime(at)
				delete(missing, key)
			}
		}
	}

	targets := make(map[string]sunCrossingTarget, len(missing))
	for key := range missing {
		if target, ok := sunCrossingTargets[key]; ok {
			if at, ok := loadCachedNext(sunCacheKey(key, c.Location.Lat, c.Location.Lon), now); ok {
				c.Sun[key] = toLocalTime(at)
				delete(missing, key)
				continue
			}
			targets[key] = target
		}
	}
	if len(targets) == 0 {
		return
	}

	const horizon = 2 * 366 * 24 * time.Hour
	found := sunCrossings(
		now.Add(time.Nanosecond), now.Add(horizon),
		c.Location.Lat, c.Location.Lon, targets,
	)
	for key, at := range found {
		c.Sun[key] = toLocalTime(at)
		storeCachedNext(sunCacheKey(key, c.Location.Lat, c.Location.Lon), now, at.UTC())
		delete(missing, key)
	}
}

// fillNextMoonRiseSet scans forward for moonrise and moonset when they do not
// occur on the calculated day.
func fillNextMoonRiseSet(c *Calc, now time.Time) {
	missingRise := !hasKey(c.Moon, "rise")
	missingSet := !hasKey(c.Moon, "set")
	if !missingRise && !missingSet {
		return
	}

	if missingRise {
		if at, ok := loadCachedNext(moonCacheKey("rise", c.Location.Lat, c.Location.Lon), now); ok {
			c.Moon["rise"] = toLocalTime(at)
			missingRise = false
		}
	}
	if missingSet {
		if at, ok := loadCachedNext(moonCacheKey("set", c.Location.Lat, c.Location.Lon), now); ok {
			c.Moon["set"] = toLocalTime(at)
			missingSet = false
		}
	}

	for offset := 0; offset <= 400 && (missingRise || missingSet); offset++ {
		day := c.dayStart.AddDate(0, 0, offset)
		times := suncalc.GetMoonTimes(day, c.Location.Lat, c.Location.Lon, false)
		if missingRise && !times.Rise.IsZero() && times.Rise.After(now) {
			c.Moon["rise"] = toLocalTime(times.Rise)
			storeCachedNext(moonCacheKey("rise", c.Location.Lat, c.Location.Lon), now, times.Rise)
			missingRise = false
		}
		if missingSet && !times.Set.IsZero() && times.Set.After(now) {
			c.Moon["set"] = toLocalTime(times.Set)
			storeCachedNext(moonCacheKey("set", c.Location.Lat, c.Location.Lon), now, times.Set)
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

	if missingTransit {
		if at, ok := loadCachedNext(moonCacheKey("transit", c.Location.Lat, c.Location.Lon), now); ok {
			c.Moon["transit"] = toLocalTime(at)
			missingTransit = false
		}
	}
	if missingNadir {
		if at, ok := loadCachedNext(moonCacheKey("nadir", c.Location.Lat, c.Location.Lon), now); ok {
			c.Moon["nadir"] = toLocalTime(at)
			missingNadir = false
		}
	}

	for offset := 0; offset <= 40 && (missingTransit || missingNadir); offset++ {
		day := c.dayStart.AddDate(0, 0, offset)
		transit, nadir := moonCulminations(day, c.Location.Lat, c.Location.Lon)
		if missingTransit && !transit.IsZero() && transit.After(now) {
			c.Moon["transit"] = toLocalTime(transit)
			storeCachedNext(moonCacheKey("transit", c.Location.Lat, c.Location.Lon), now, transit)
			missingTransit = false
		}
		if missingNadir && !nadir.IsZero() && nadir.After(now) {
			c.Moon["nadir"] = toLocalTime(nadir)
			storeCachedNext(moonCacheKey("nadir", c.Location.Lat, c.Location.Lon), now, nadir)
			missingNadir = false
		}
	}
}

// fillNextMoonNodes finds the next ascending or descending node crossing.
func fillNextMoonNodes(c *Calc, now time.Time) {
	for _, node := range []struct {
		key   string
		north bool
	}{
		{key: "node_north", north: true},
		{key: "node_south", north: false},
	} {
		if hasKey(c.Moon, node.key) {
			continue
		}
		at, ok := cachedNextEvent("node:"+node.key, now, func() (time.Time, bool) {
			return nextMoonNodeCrossing(now, node.north)
		})
		if ok {
			c.Moon[node.key] = toLocalTime(at)
		}
	}
}

func nextMoonNodeCrossing(after time.Time, north bool) (time.Time, bool) {
	const step = 6 * time.Hour
	const horizon = 45 * 24 * time.Hour
	previousTime, previous := after, lunarLatitude(after)
	for at := after.Add(step); at.Sub(after) <= horizon; at = at.Add(step) {
		latitude := lunarLatitude(at)
		crossed := (north && previous < 0 && latitude >= 0) ||
			(!north && previous > 0 && latitude <= 0)
		if crossed {
			return refineLatitudeCrossing(previousTime, at), true
		}
		previousTime, previous = at, latitude
	}
	return time.Time{}, false
}

// fillNextMoonDeclination finds the next declination maximum or minimum.
func fillNextMoonDeclination(c *Calc, now time.Time) {
	if !hasKey(c.Moon, "declination_max") {
		at, ok := cachedNextEvent("declination_max", now, func() (time.Time, bool) {
			return nextValueExtreme(now, 45*24*time.Hour, lunarDeclination, false)
		})
		if ok {
			c.Moon["declination_max"] = toLocalTime(at)
		}
	}
	if !hasKey(c.Moon, "declination_min") {
		at, ok := cachedNextEvent("declination_min", now, func() (time.Time, bool) {
			return nextValueExtreme(now, 45*24*time.Hour, lunarDeclination, true)
		})
		if ok {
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
		at, ok := cachedNextEvent("phase:"+phase.key, now, func() (time.Time, bool) {
			return angleCrossing(now, now.Add(45*24*time.Hour), phase.angle, moonElongation)
		})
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
		at, ok := cachedNextEvent("apsis:perigee", now, func() (time.Time, bool) {
			return nextValueExtreme(now, 45*24*time.Hour, distance, true)
		})
		if ok {
			c.Moon["perigee"] = toLocalTime(at)
		}
	}
	if !hasKey(c.Moon, "apogee") {
		at, ok := cachedNextEvent("apsis:apogee", now, func() (time.Time, bool) {
			return nextValueExtreme(now, 45*24*time.Hour, distance, false)
		})
		if ok {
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
		at, ok := cachedNextEvent("libration:"+target.key, now, func() (time.Time, bool) {
			return nextValueExtreme(now, 45*24*time.Hour, target.value, target.minimum)
		})
		if ok {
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
