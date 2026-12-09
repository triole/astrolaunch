package calc

import (
	"math"
	"time"
)

// Lunar eclipse shadow geometry. Radii are physical, distances in kilometres.
const (
	moonRadiusKM  = 1737.4
	earthRadiusKM = 6378.14
	sunRadiusKM   = 696000.0
	auKM          = 149597870.7
)

// moonPhaseTargets are the elongations of the four principal phases.
var moonPhaseTargets = []struct {
	key   string
	angle float64
}{
	{key: "new", angle: 0},
	{key: "first_quarter", angle: 90},
	{key: "full", angle: 180},
	{key: "last_quarter", angle: 270},
}

// addMoonPhases stores the principal phases that occur within the day window.
func addMoonPhases(moon tMoonLight, start, end time.Time) {
	for _, phase := range moonPhaseTargets {
		if at, ok := angleCrossing(start, end, phase.angle, moonElongation); ok {
			moon[phase.key] = toLocalTime(at)
		}
	}
}

// addMoonApsides stores perigee and apogee when they occur within the day.
// The step only has to bracket the smooth extremum; refineValueExtreme narrows
// it to a second.
func addMoonApsides(moon tMoonLight, start, end time.Time) {
	const step = 10 * time.Minute
	distance := func(at time.Time) float64 {
		_, _, value := lunarPosition(at)
		return value
	}

	from, to := start.Add(-step), end.Add(step)
	prevT, prev := from, distance(from)
	curT, cur := from.Add(step), distance(from.Add(step))
	for nextT := curT.Add(step); !nextT.After(to); nextT = nextT.Add(step) {
		next := distance(nextT)
		if cur < prev && cur <= next {
			at := refineValueExtreme(prevT, nextT, distance, true)
			if !at.Before(start) && !at.After(end) {
				moon["perigee"] = toLocalTime(at)
			}
		}
		if cur > prev && cur >= next {
			at := refineValueExtreme(prevT, nextT, distance, false)
			if !at.Before(start) && !at.After(end) {
				moon["apogee"] = toLocalTime(at)
			}
		}
		prevT, prev, curT, cur = curT, cur, nextT, next
	}
}

// librationSample is one sample of both libration angles.
type librationSample struct {
	at        time.Time
	longitude float64
	latitude  float64
}

// addLunarLibration stores the geocentric optical libration extrema that occur
// within the day. Topocentric (diurnal) libration is not modelled.
func addLunarLibration(moon tMoonLight, start, end time.Time) {
	const step = 10 * time.Minute

	from, to := start.Add(-step), end.Add(step)
	samples := make([]librationSample, 0, int(to.Sub(from)/step)+1)
	for at := from; !at.After(to); at = at.Add(step) {
		longitude, latitude := moonLibration(at)
		samples = append(samples, librationSample{at: at, longitude: longitude, latitude: latitude})
	}

	for i := 1; i < len(samples)-1; i++ {
		previous, current, next := samples[i-1], samples[i], samples[i+1]
		addExtreme := func(key string, value func(librationSample) float64, minimum bool) {
			left, middle, right := value(previous), value(current), value(next)
			if minimum {
				if middle >= left || middle > right {
					return
				}
			} else if middle <= left || middle < right {
				return
			}
			at := refineValueExtreme(
				previous.at, next.at,
				func(at time.Time) float64 {
					longitude, latitude := moonLibration(at)
					return value(librationSample{longitude: longitude, latitude: latitude})
				},
				minimum,
			)
			if !at.Before(start) && !at.After(end) {
				moon[key] = toLocalTime(at)
			}
		}
		addExtreme("libration_longitude_max", func(s librationSample) float64 { return s.longitude }, false)
		addExtreme("libration_longitude_min", func(s librationSample) float64 { return s.longitude }, true)
		addExtreme("libration_latitude_max", func(s librationSample) float64 { return s.latitude }, false)
		addExtreme("libration_latitude_min", func(s librationSample) float64 { return s.latitude }, true)
	}
}

// lunarShadowState describes the Moon's position relative to the shadow axis.
type lunarShadowState struct {
	separation     float64
	moonRadius     float64
	umbraRadius    float64
	penumbraRadius float64
}

// lunarShadow computes the angular separation between the Moon and the
// antisolar point, and the angular radii of the Moon and Earth's shadows.
func lunarShadow(at time.Time) lunarShadowState {
	longitude, latitude, moonDistance := lunarPosition(at)
	sunLongitude := math.Mod(solarLongitude(at)/radPerDegree, 360)

	deltaLongitude := (longitude - sunLongitude - 180) * radPerDegree
	cosSeparation := math.Cos(latitude*radPerDegree) * math.Cos(deltaLongitude)
	separation := math.Acos(clamp(cosSeparation, -1, 1))

	sunDistance := earthSunDistance(at) * auKM
	umbra := earthRadiusKM - (sunRadiusKM-earthRadiusKM)*moonDistance/sunDistance
	penumbra := earthRadiusKM + (sunRadiusKM+earthRadiusKM)*moonDistance/sunDistance

	return lunarShadowState{
		separation:     separation,
		moonRadius:     math.Asin(clamp(moonRadiusKM/moonDistance, -1, 1)),
		umbraRadius:    math.Asin(clamp(umbra/moonDistance, -1, 1)),
		penumbraRadius: math.Asin(clamp(penumbra/moonDistance, -1, 1)),
	}
}

// addLunarEclipse stores the contacts of a lunar eclipse whose full moon falls
// near the day. Contacts are geocentric and therefore the same everywhere;
// visibility depends on the Moon's altitude at the observer.
func addLunarEclipse(moon tMoonLight, start, end time.Time) {
	fullMoon, ok := angleCrossing(
		start.Add(-12*time.Hour), end.Add(12*time.Hour), 180, moonElongation,
	)
	if !ok {
		return
	}
	for key, at := range lunarEclipseContacts(fullMoon) {
		if !at.Before(start) && !at.After(end) {
			moon[key] = toLocalTime(at)
		}
	}
}

// lunarEclipseContacts returns the maximum and contact times of the lunar
// eclipse at fullMoon, or nil when the Moon misses Earth's penumbra.
func lunarEclipseContacts(fullMoon time.Time) map[string]time.Time {
	state := lunarShadow(fullMoon)
	if state.separation >= state.penumbraRadius+state.moonRadius {
		return nil
	}

	maximum := refineSeparationMinimum(fullMoon)
	contacts := map[string]time.Time{"eclipse_maximum": maximum}
	specs := []struct {
		key       string
		penumbral bool
		inner     bool
		direction int
	}{
		{key: "eclipse_penumbral_start", penumbral: true, direction: -1},
		{key: "eclipse_umbral_start", direction: -1},
		{key: "eclipse_total_start", inner: true, direction: -1},
		{key: "eclipse_total_end", inner: true, direction: 1},
		{key: "eclipse_umbral_end", direction: 1},
		{key: "eclipse_penumbral_end", penumbral: true, direction: 1},
	}
	for _, contact := range specs {
		at, ok := findEclipseContact(maximum, contact.penumbral, contact.inner, contact.direction)
		if ok {
			contacts[contact.key] = at
		}
	}
	return contacts
}

// refineSeparationMinimum narrows the closest approach of the Moon to the
// shadow axis near the full moon.
func refineSeparationMinimum(center time.Time) time.Time {
	lo, hi := center.Add(-2*time.Hour), center.Add(2*time.Hour)
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		left, right := lo.Add(third), hi.Add(-third)
		if lunarShadow(left).separation < lunarShadow(right).separation {
			hi = right
		} else {
			lo = left
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// findEclipseContact walks outward from the maximum until the given shadow
// boundary is crossed, then bisects it.
func findEclipseContact(
	maximum time.Time, penumbral, inner bool, direction int,
) (time.Time, bool) {
	const limit = 7 * time.Hour
	margin := func(at time.Time) float64 {
		state := lunarShadow(at)
		radius, sign := state.penumbraRadius, 1.0
		if !penumbral {
			radius = state.umbraRadius
		}
		if inner {
			sign = -1
		}
		return state.separation - (radius + sign*state.moonRadius)
	}

	if margin(maximum) >= 0 {
		return time.Time{}, false
	}
	step := time.Duration(direction) * 5 * time.Minute
	previous := maximum
	for at := maximum.Add(step); absDuration(at.Sub(maximum)) <= limit; at = at.Add(step) {
		if margin(at) >= 0 {
			lo, hi := previous, at
			if direction < 0 {
				lo, hi = at, previous
			}
			// lo is outside, hi is inside.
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

// refineValueExtreme narrows a bracketed value extremum to a second.
func refineValueExtreme(
	lo, hi time.Time, value func(time.Time) float64, minimum bool,
) time.Time {
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		left, right := lo.Add(third), hi.Add(-third)
		leftValue, rightValue := value(left), value(right)
		better := leftValue < rightValue
		if !minimum {
			better = leftValue > rightValue
		}
		if better {
			hi = right
		} else {
			lo = left
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func absDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}

// lunarLatitude returns the Moon's ecliptic latitude in degrees.
func lunarLatitude(at time.Time) float64 {
	_, latitude, _ := lunarPosition(at)
	return latitude
}

// lunarDeclination returns the Moon's declination in radians.
func lunarDeclination(at time.Time) float64 {
	longitude, latitude, _ := lunarPosition(at)
	t := (julianDay(at) - 2451545.0) / 36525.0
	obliquity := meanObliquity(t)
	sine := math.Sin(latitude*radPerDegree)*math.Cos(obliquity) +
		math.Cos(latitude*radPerDegree)*math.Sin(obliquity)*
			math.Sin(longitude*radPerDegree)
	return math.Asin(clamp(sine, -1, 1))
}

// addMoonNodes stores ecliptic node crossings that occur within the day.
func addMoonNodes(moon tMoonLight, start, end time.Time) {
	const step = 10 * time.Minute

	from, to := start.Add(-step), end.Add(step)
	previousTime, previous := from, lunarLatitude(from)
	for at := from.Add(step); !at.After(to); at = at.Add(step) {
		latitude := lunarLatitude(at)
		if previous < 0 && latitude >= 0 {
			crossing := refineLatitudeCrossing(previousTime, at)
			if !crossing.Before(start) && !crossing.After(end) {
				moon["node_north"] = toLocalTime(crossing)
			}
		}
		if previous > 0 && latitude <= 0 {
			crossing := refineLatitudeCrossing(previousTime, at)
			if !crossing.Before(start) && !crossing.After(end) {
				moon["node_south"] = toLocalTime(crossing)
			}
		}
		previousTime, previous = at, latitude
	}
}

// refineLatitudeCrossing narrows a latitude sign change to a second.
func refineLatitudeCrossing(lo, hi time.Time) time.Time {
	low := lunarLatitude(lo)
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		value := lunarLatitude(mid)
		if (value < 0) == (low < 0) {
			lo, low = mid, value
		} else {
			hi = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// addMoonDeclinationExtrema stores the day's declination maximum and minimum.
func addMoonDeclinationExtrema(moon tMoonLight, start, end time.Time) {
	const step = 10 * time.Minute

	from, to := start.Add(-step), end.Add(step)
	previousTime, previous := from, lunarDeclination(from)
	currentTime, current := from.Add(step), lunarDeclination(from.Add(step))
	for next := currentTime.Add(step); !next.After(to); next = next.Add(step) {
		nextValue := lunarDeclination(next)
		if current > previous && current >= nextValue {
			at := refineValueExtreme(previousTime, next, lunarDeclination, false)
			if !at.Before(start) && !at.After(end) {
				moon["declination_max"] = toLocalTime(at)
			}
		}
		if current < previous && current <= nextValue {
			at := refineValueExtreme(previousTime, next, lunarDeclination, true)
			if !at.Before(start) && !at.After(end) {
				moon["declination_min"] = toLocalTime(at)
			}
		}
		previousTime, previous = currentTime, current
		currentTime, current = next, nextValue
	}
}
