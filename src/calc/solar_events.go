package calc

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// vector3 is a Cartesian vector in kilometres.
type vector3 struct {
	x, y, z float64
}

func (a vector3) add(b vector3) vector3 {
	return vector3{a.x + b.x, a.y + b.y, a.z + b.z}
}

func (a vector3) sub(b vector3) vector3 {
	return vector3{a.x - b.x, a.y - b.y, a.z - b.z}
}

func (a vector3) scale(value float64) vector3 {
	return vector3{a.x * value, a.y * value, a.z * value}
}

func (a vector3) dot(b vector3) float64 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

func (a vector3) norm() float64 {
	return math.Sqrt(a.dot(a))
}

func (a vector3) unit() vector3 {
	length := a.norm()
	if length == 0 {
		return vector3{}
	}
	return a.scale(1 / length)
}

// eclipticPoint converts ecliptic longitude and latitude in radians and a
// distance in kilometres to a Cartesian vector.
func eclipticPoint(longitude, latitude, distance float64) vector3 {
	return vector3{
		x: distance * math.Cos(latitude) * math.Cos(longitude),
		y: distance * math.Cos(latitude) * math.Sin(longitude),
		z: distance * math.Sin(latitude),
	}
}

// solarShadowState describes the shadow axis relative to Earth's centre.
type solarShadowState struct {
	penumbraMargin float64
	centralMargin  float64
	axisDistance   float64
}

// solarShadow computes the penumbra and central shadow margins. A negative
// margin means that shadow touches Earth.
func solarShadow(at time.Time) solarShadowState {
	sunLongitude := solarLongitude(at)
	sunDistance := earthSunDistance(at) * auKM
	moonLongitude, moonLatitude, moonDistance := lunarPosition(at)

	sun := eclipticPoint(sunLongitude, 0, sunDistance)
	moon := eclipticPoint(
		moonLongitude*radPerDegree, moonLatitude*radPerDegree, moonDistance,
	)
	axis := moon.sub(sun)
	length := axis.norm()
	direction := axis.unit()

	along := -moon.dot(direction)
	if along < 0 {
		along = 0
	}
	closest := moon.add(direction.scale(along))
	distance := closest.norm()

	penumbraRadius := moonRadiusKM + along*(sunRadiusKM+moonRadiusKM)/length
	centralRadius := math.Abs(moonRadiusKM - along*(sunRadiusKM-moonRadiusKM)/length)

	return solarShadowState{
		penumbraMargin: distance - (earthRadiusKM + penumbraRadius),
		centralMargin:  distance - (earthRadiusKM + centralRadius),
		axisDistance:   distance,
	}
}

// addSolarEclipse stores global solar eclipse contacts whose times fall inside
// the day. Contacts are geocentric; local visibility and magnitude are not
// modelled.
func addSolarEclipse(sun tSunLight, start, end time.Time) {
	newMoon, ok := angleCrossing(start.Add(-12*time.Hour), end.Add(12*time.Hour), 0, moonElongation)
	if !ok {
		return
	}
	for key, at := range solarEclipseContacts(newMoon) {
		if !at.Before(start) && !at.After(end) {
			sun[key] = toLocalTime(at)
		}
	}
}

// solarEclipseContacts returns the global contacts of the solar eclipse at the
// given new moon, or nil if the penumbra misses Earth.
func solarEclipseContacts(newMoon time.Time) map[string]time.Time {
	if solarShadow(newMoon).penumbraMargin >= 0 {
		return nil
	}

	maximum := refineSolarMaximum(newMoon)
	contacts := map[string]time.Time{"eclipse_maximum": maximum}
	penumbra := func(at time.Time) float64 { return solarShadow(at).penumbraMargin }
	if at, ok := findSolarContact(maximum, penumbra, -1); ok {
		contacts["eclipse_partial_start"] = at
	}
	if at, ok := findSolarContact(maximum, penumbra, 1); ok {
		contacts["eclipse_partial_end"] = at
	}

	if solarShadow(maximum).centralMargin < 0 {
		central := func(at time.Time) float64 { return solarShadow(at).centralMargin }
		if at, ok := findSolarContact(maximum, central, -1); ok {
			contacts["eclipse_central_start"] = at
		}
		if at, ok := findSolarContact(maximum, central, 1); ok {
			contacts["eclipse_central_end"] = at
		}
	}
	return contacts
}

// refineSolarMaximum finds the instant when the shadow axis is closest to
// Earth's centre near the new moon.
func refineSolarMaximum(center time.Time) time.Time {
	lo, hi := center.Add(-3*time.Hour), center.Add(3*time.Hour)
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		left, right := lo.Add(third), hi.Add(-third)
		if solarShadow(left).axisDistance < solarShadow(right).axisDistance {
			hi = right
		} else {
			lo = left
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// findSolarContact walks outward from the maximum until the given shadow
// margin is crossed, then bisects it.
func findSolarContact(maximum time.Time, margin func(time.Time) float64, direction int) (time.Time, bool) {
	const limit = 8 * time.Hour
	if margin(maximum) >= 0 {
		return time.Time{}, false
	}

	step := time.Duration(direction) * time.Minute
	previous := maximum
	for at := maximum.Add(step); absDuration(at.Sub(maximum)) <= limit; at = at.Add(step) {
		if margin(at) >= 0 {
			lo, hi := previous, at
			if direction < 0 {
				lo, hi = at, previous
			}
			for hi.Sub(lo) > time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if margin(mid) >= 0 {
					lo = mid
				} else {
					hi = mid
				}
			}
			return lo.Add(hi.Sub(lo) / 2), true
		}
		previous = at
	}
	return time.Time{}, false
}

// solarEclipseTimeline caches global contacts over a multi-year range.
var solarEclipseTimeline struct {
	sync.Mutex
	from, to time.Time
	events   map[string][]time.Time
}

// fillNextSolarEclipses fills absent solar eclipse contacts with their next
// global occurrence.
func fillNextSolarEclipses(c *Calc, now time.Time) {
	missing := make([]string, 0, 5)
	for key := range validSunEvents {
		if strings.HasPrefix(key, "eclipse_") && !hasKey(c.Sun, key) {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return
	}
	for key, at := range nextSolarEclipseEvents(now, missing) {
		c.Sun[key] = at
	}
}

func nextSolarEclipseEvents(now time.Time, keys []string) map[string]time.Time {
	solarEclipseTimeline.Lock()
	defer solarEclipseTimeline.Unlock()

	if solarEclipseTimeline.events == nil ||
		now.Before(solarEclipseTimeline.from) ||
		now.After(solarEclipseTimeline.to) {
		buildSolarEclipseTimeline(now)
	}

	next := make(map[string]time.Time, len(keys))
	for _, key := range keys {
		for _, at := range solarEclipseTimeline.events[key] {
			if at.After(now) {
				next[key] = toLocalTime(at)
				break
			}
		}
	}
	return next
}

func buildSolarEclipseTimeline(now time.Time) {
	from := time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(now.Year()+12, 1, 1, 0, 0, 0, 0, time.UTC)

	events := make(map[string][]time.Time)
	cursor := from
	for {
		newMoon, ok := angleCrossing(cursor, cursor.Add(35*24*time.Hour), 0, moonElongation)
		if !ok || newMoon.After(to) {
			break
		}
		for key, at := range solarEclipseContacts(newMoon) {
			if !at.Before(from) && at.Before(to) {
				events[key] = append(events[key], at)
			}
		}
		cursor = newMoon.Add(24 * time.Hour)
	}
	for key := range events {
		sort.Slice(events[key], func(i, j int) bool {
			return events[key][i].Before(events[key][j])
		})
	}

	solarEclipseTimeline.from = from
	solarEclipseTimeline.to = to
	solarEclipseTimeline.events = events
}
