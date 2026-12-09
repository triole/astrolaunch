package calc

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sixdouglas/suncalc"
)

// blueHourAngle is the solar altitude that separates blue hour from golden
// hour. suncalc's golden hour keys end at +6 degrees, so the -4 degree crossing
// fills the gap between golden hour and civil twilight.
const blueHourAngle = -4.0

// radPerDegree converts degrees to radians.
const radPerDegree = math.Pi / 180

// seasonDefinition is one point of the solar year, identified by the sun's
// apparent ecliptic longitude. Keys lists the selectors it feeds; the cardinal
// points also feed their seasonal aliases. The nominal day is only the center of
// a search window, because the exact date moves by a day or two between years.
type seasonDefinition struct {
	keys      []string
	month     time.Month
	day       int
	longitude float64
}

var seasonDefinitions = []seasonDefinition{
	{keys: []string{"cross_quarter_winter"}, month: time.February, day: 4, longitude: 315},
	{keys: []string{"equinox", "spring_equinox"}, month: time.March, day: 20, longitude: 0},
	{keys: []string{"cross_quarter_spring"}, month: time.May, day: 5, longitude: 45},
	{keys: []string{"summer_solstice"}, month: time.June, day: 21, longitude: 90},
	{keys: []string{"cross_quarter_summer"}, month: time.August, day: 7, longitude: 135},
	{keys: []string{"equinox", "autumn_equinox"}, month: time.September, day: 22, longitude: 180},
	{keys: []string{"cross_quarter_autumn"}, month: time.November, day: 7, longitude: 225},
	{keys: []string{"winter_solstice"}, month: time.December, day: 21, longitude: 270},
}

// apsisDefinition is one end of Earth's orbit. minimum selects perihelion;
// otherwise the event is aphelion.
type apsisDefinition struct {
	key     string
	month   time.Month
	day     int
	minimum bool
}

var apsisDefinitions = []apsisDefinition{
	{key: "perihelion", month: time.January, day: 4, minimum: true},
	{key: "aphelion", month: time.July, day: 5, minimum: false},
}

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
	calc.Sun = sunEventsForDay(date, lat, lon)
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

	moonDayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	moonDayEnd := moonDayStart.Add(24 * time.Hour)
	calc.dayStart = moonDayStart
	addMoonPhases(calc.Moon, moonDayStart, moonDayEnd)
	addMoonApsides(calc.Moon, moonDayStart, moonDayEnd)
	addLunarEclipse(calc.Moon, moonDayStart, moonDayEnd)
	addLunarLibration(calc.Moon, moonDayStart, moonDayEnd)
	addMoonNodes(calc.Moon, moonDayStart, moonDayEnd)
	addMoonDeclinationExtrema(calc.Moon, moonDayStart, moonDayEnd)
	addSolarEclipse(calc.Sun, moonDayStart, moonDayEnd)

	// Equinoxes and solstices are global instants, independent of the location
	// and of the date being calculated. Both maps always hold the next
	// upcoming instance after now.
	calc.Season = nextSeason(now)
	calc.Day.Length, calc.Day.LengthHR = dayLength(calc.Sun, noon, lat, lon)

	calc.daily = make(map[string]struct{}, len(calc.Sun)+len(calc.Moon))
	for key := range calc.Sun {
		calc.daily["sun."+key] = struct{}{}
	}
	for key := range calc.Moon {
		calc.daily["moon."+key] = struct{}{}
	}
	fillNextEvents(&calc, now)
	return
}

// sunEventsForDay calculates the daily sun events for the solar day around
// noon. Solar noon and nadir come from suncalc; the threshold events are found
// by direction-aware altitude crossings, because suncalc's daily table cannot
// represent them near the poles, where a threshold is crossed once or twice a
// year rather than daily. Events that do not occur are omitted.
func sunEventsForDay(date time.Time, lat, lon float64) tSunLight {
	sun := make(tSunLight)
	noon := solarNoon(date, lon)
	arr := suncalc.GetTimes(noon, lat, lon)
	if val := arr[suncalc.SolarNoon].Value; !val.IsZero() {
		sun["solar_noon"] = toLocalTime(val)
	}
	if val := arr[suncalc.Nadir].Value; !val.IsZero() {
		sun["nadir"] = toLocalTime(val)
	}
	for key, at := range sunCrossings(noon.Add(-12*time.Hour), noon.Add(12*time.Hour), lat, lon, sunCrossingTargets) {
		sun[key] = toLocalTime(at)
	}
	return sun
}

// nextSeason returns the next upcoming instance of each seasonal selector after
// now. Two years of candidates are enough for the next instance of each type.
func nextSeason(now time.Time) tSeason {
	next := make(tSeason, len(validSeasonEvents))
	years := []int{now.Year(), now.Year() + 1}

	for i, def := range seasonDefinitions {
		for _, year := range years {
			at, ok := cachedSeasonEvent(0, i, year, func() (time.Time, bool) {
				return seasonEvent(year, def)
			})
			if !ok {
				continue
			}
			keepNextSeason(next, def.keys, at, now)
		}
	}
	for i, def := range apsisDefinitions {
		for _, year := range years {
			at, ok := cachedSeasonEvent(1, i, year, func() (time.Time, bool) {
				return apsisEvent(year, def)
			})
			if !ok {
				continue
			}
			keepNextSeason(next, []string{def.key}, at, now)
		}
	}
	return next
}

// seasonEventCache keeps the yearly seasonal and apsis instants. They are
// global and deterministic, so a multi-day range would otherwise recompute the
// same VSOP searches for every day.
type seasonEventCacheKey struct {
	scope uint8 // 0 = season definitions, 1 = apsis definitions
	index int
	year  int
}

type seasonEventCacheValue struct {
	at time.Time
	ok bool
}

const maxCachedSeasonEvents = 1024

var seasonEventsCache struct {
	sync.Mutex
	values map[seasonEventCacheKey]seasonEventCacheValue
}

func init() {
	seasonEventsCache.values = make(map[seasonEventCacheKey]seasonEventCacheValue)
}

func cachedSeasonEvent(
	scope uint8, index, year int, compute func() (time.Time, bool),
) (time.Time, bool) {
	key := seasonEventCacheKey{scope: scope, index: index, year: year}
	seasonEventsCache.Lock()
	if cached, ok := seasonEventsCache.values[key]; ok {
		seasonEventsCache.Unlock()
		return cached.at, cached.ok
	}
	seasonEventsCache.Unlock()

	at, ok := compute()

	seasonEventsCache.Lock()
	defer seasonEventsCache.Unlock()
	if _, exists := seasonEventsCache.values[key]; !exists && len(seasonEventsCache.values) >= maxCachedSeasonEvents {
		for victim := range seasonEventsCache.values {
			delete(seasonEventsCache.values, victim)
			break
		}
	}
	seasonEventsCache.values[key] = seasonEventCacheValue{at: at, ok: ok}
	return at, ok
}

// keepNextSeason stores at under every key when it is upcoming and earlier than
// the instance already found for that key.
func keepNextSeason(next tSeason, keys []string, at, now time.Time) {
	if at.Before(now) {
		return
	}
	for _, key := range keys {
		if current, exists := next[key]; !exists || at.Before(current) {
			next[key] = toLocalTime(at)
		}
	}
}

// seasonEvent finds def in year. The search window is wide enough for the few
// days a solar-longitude event can move from year to year.
func seasonEvent(year int, def seasonDefinition) (time.Time, bool) {
	center := time.Date(year, def.month, def.day, 0, 0, 0, 0, time.UTC)
	return solarLongitudeCrossing(
		center.AddDate(0, 0, -3), center.AddDate(0, 0, 3), def.longitude,
	)
}

// apsisEvent finds perihelion or aphelion in year. The window is wide enough to
// contain the single extremum even when the date moves by several days.
func apsisEvent(year int, def apsisDefinition) (time.Time, bool) {
	center := time.Date(year, def.month, def.day, 0, 0, 0, 0, time.UTC)
	return distanceExtreme(
		center.AddDate(0, 0, -10), center.AddDate(0, 0, 10), def.minimum,
	)
}

// distanceExtreme returns the first local minimum or maximum of the Earth-Sun
// distance in [start, end].
func distanceExtreme(start, end time.Time, minimum bool) (time.Time, bool) {
	const step = 6 * time.Hour

	prevT, prev := start, earthSunDistance(start)
	curT, cur := start.Add(step), earthSunDistance(start.Add(step))
	for nextT := curT.Add(step); !nextT.After(end); nextT = nextT.Add(step) {
		next := earthSunDistance(nextT)
		if minimum && cur < prev && cur <= next {
			return refineDistance(prevT, nextT, true), true
		}
		if !minimum && cur > prev && cur >= next {
			return refineDistance(prevT, nextT, false), true
		}
		prevT, prev, curT, cur = curT, cur, nextT, next
	}
	return time.Time{}, false
}

// refineDistance narrows a bracketed distance extremum to a second.
func refineDistance(lo, hi time.Time, minimum bool) time.Time {
	for hi.Sub(lo) > time.Second {
		third := hi.Sub(lo) / 3
		left, right := lo.Add(third), hi.Add(-third)
		leftDistance, rightDistance := earthSunDistance(left), earthSunDistance(right)
		better := leftDistance < rightDistance
		if !minimum {
			better = leftDistance > rightDistance
		}
		if better {
			hi = right
		} else {
			lo = left
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// julianDay returns the Julian Day for at. The Unix epoch is JD 2440587.5.
func julianDay(at time.Time) float64 {
	return float64(at.UTC().UnixMilli())/86400000 + 2440587.5
}

// vsopValue evaluates a VSOP87 series set at tau Julian millennia since J2000.0
// and returns the sum in its base unit (1e-8 radians or AU).
func vsopValue(series []vsopSeries, tau float64) float64 {
	total, power := 0.0, 1.0
	for _, terms := range series {
		sum := 0.0
		for _, term := range terms {
			sum += term.a * math.Cos(term.b+term.c*tau)
		}
		total += sum * power
		power *= tau
	}
	return total / 1e8
}

// earthHeliocentric returns Earth's heliocentric ecliptic longitude in radians
// and radius vector in AU.
func earthHeliocentric(at time.Time) (longitude, radius float64) {
	tau := (julianDay(at) - 2451545.0) / 365250.0
	return vsopValue(earthLongitude, tau), vsopValue(earthRadius, tau)
}

// earthSunDistance returns the Earth-Sun distance in AU.
func earthSunDistance(at time.Time) float64 {
	_, radius := earthHeliocentric(at)
	return radius
}

// nutationLongitude returns the nutation in longitude in arcseconds, using the
// four dominant terms of Meeus, Astronomical Algorithms, chapter 22.
func nutationLongitude(at time.Time) float64 {
	t := (julianDay(at) - 2451545.0) / 36525.0
	omega := (125.04452 - 1934.136261*t + 0.0020708*t*t + t*t*t/450000) * radPerDegree
	sun := (280.4665 + 36000.7698*t) * radPerDegree
	moon := (218.3165 + 481267.8813*t) * radPerDegree
	return -17.20*math.Sin(omega) -
		1.32*math.Sin(2*sun) -
		0.23*math.Sin(2*moon) +
		0.21*math.Sin(2*omega)
}

// solarLongitude returns the sun's apparent geocentric ecliptic longitude in
// radians. The truncated VSOP87 series is accurate enough that season instants
// match published times to within a few minutes; suncalc's own simpler model
// drifts by several hours for these events.
func solarLongitude(at time.Time) float64 {
	longitude, radius := earthHeliocentric(at)
	correction := nutationLongitude(at)/3600 - 20.4898/(3600*radius)
	return longitude + math.Pi + correction*radPerDegree
}

// solarLongitudeCrossing returns the instant in [start, end] at which the sun's
// apparent longitude passes targetDeg. Each target is reached once a year, so a
// window of a few days contains at most one crossing.
func solarLongitudeCrossing(start, end time.Time, targetDeg float64) (time.Time, bool) {
	return angleCrossing(start, end, targetDeg, solarLongitude)
}

// angleCrossing returns the instant in [start, end] at which angle passes
// targetDeg. The angle must increase across the target.
func angleCrossing(
	start, end time.Time, targetDeg float64, angle func(time.Time) float64,
) (time.Time, bool) {
	const step = 6 * time.Hour
	target := targetDeg * radPerDegree
	modDelta := func(at time.Time) float64 {
		delta := math.Mod(angle(at)-target, 2*math.Pi)
		if delta < 0 {
			delta += 2 * math.Pi
		}
		return delta
	}

	// One step before start brackets a crossing exactly at midnight.
	prevT, prev := start.Add(-step), modDelta(start.Add(-step))
	for curT := start; !curT.After(end); curT = curT.Add(step) {
		cur := modDelta(curT)
		if cur < prev {
			at := refineAngle(prevT, curT, target, angle)
			if !at.Before(start) && !at.After(end) {
				return at, true
			}
		}
		prevT, prev = curT, cur
	}
	return time.Time{}, false
}

// refineAngle narrows a bracketed angle crossing to a second.
func refineAngle(lo, hi time.Time, target float64, angle func(time.Time) float64) time.Time {
	delta := func(at time.Time) float64 {
		return math.Remainder(angle(at)-target, 2*math.Pi)
	}
	flo := delta(lo)
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		fmid := delta(mid)
		if (fmid < 0) == (flo < 0) {
			lo, flo = mid, fmid
		} else {
			hi = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2)
}

// sunCrossing returns the instant between lo and hi where the sun's altitude
// crosses angleDeg. It reports false when both ends are on the same side, for
// example when the sun never reaches that angle on this date and location.
func sunCrossing(lo, hi time.Time, lat, lon, angleDeg float64) (time.Time, bool) {
	target := angleDeg * radPerDegree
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
