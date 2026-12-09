package calc

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sixdouglas/suncalc"
)

func TestParseSelector(t *testing.T) {
	valid := []struct {
		input  string
		source string
		event  string
	}{
		{input: "sun.dawn", source: "sun", event: "dawn"},
		{input: "moon.rise", source: "moon", event: "rise"},
		{input: "season.winter_solstice", source: "season", event: "winter_solstice"},
		{input: "Sun.dawn", source: "sun", event: "dawn"},
	}
	for _, tc := range valid {
		source, event, err := ParseSelector(tc.input)
		if err != nil {
			t.Fatalf("ParseSelector(%q) error: %v", tc.input, err)
		}
		if source != tc.source || event != tc.event {
			t.Fatalf("ParseSelector(%q) = %q/%q, want %q/%q", tc.input, source, event, tc.source, tc.event)
		}
	}

	invalid := []string{
		"", "dawn", "mars.dawn", "sun.", ".dawn", "sun.dawn.extra",
		"sun.nope", "moon.nope", "season.nope", "season.solstice",
		"season.", "sun.DAWN", "sun. dawn", "sun.june_solstice",
	}
	for _, input := range invalid {
		if _, _, err := ParseSelector(input); err == nil {
			t.Fatalf("ParseSelector(%q) succeeded, want error", input)
		}
	}
}

func TestParseSelectorCoversGeneratedKeys(t *testing.T) {
	c := Init(time.Now(), 51.5, -0.1)
	for key := range c.Sun {
		if _, _, err := ParseSelector("sun." + key); err != nil {
			t.Fatalf("generated sun key %q is not accepted: %v", key, err)
		}
	}
	for key := range c.Moon {
		if _, _, err := ParseSelector("moon." + key); err != nil {
			t.Fatalf("generated moon key %q is not accepted: %v", key, err)
		}
	}
	for key := range c.Season {
		if _, _, err := ParseSelector("season." + key); err != nil {
			t.Fatalf("generated season key %q is not accepted: %v", key, err)
		}
	}
}

func TestInitUsesRequestedCalendarDay(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		lat  float64
		lon  float64
	}{
		{name: "london", lat: 51.5, lon: -0.128},
		{name: "new york", lat: 40.7, lon: -74.0},
		{name: "berlin", lat: 52.52, lon: 13.4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Init(date, tc.lat, tc.lon)
			offset := time.Duration(tc.lon / 15 * float64(time.Hour))
			for _, selector := range []string{"sun.rise", "sun.set", "sun.solar_noon"} {
				tim, err := c.GetTime(selector)
				if err != nil {
					t.Fatalf("GetTime(%q) error: %v", selector, err)
				}
				got := tim.UTC().Add(offset).Format("2006-01-02")
				if got != "2024-06-01" {
					t.Fatalf("%s %s = %s, want 2024-06-01", tc.name, selector, got)
				}
			}
		})
	}
}

func TestInitLocalizesMoonTimes(t *testing.T) {
	c := Init(time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC), 52.52, 13.4)
	for _, key := range []string{"rise", "set"} {
		if c.Moon[key].IsZero() {
			t.Fatalf("moon.%s is unavailable", key)
		}
		if got := c.Moon[key].Location().String(); got != time.Local.String() {
			t.Fatalf("moon.%s location = %q, want %q", key, got, time.Local.String())
		}
	}
}

func TestLocalDateUsesLocationLongitude(t *testing.T) {
	now := time.Date(2024, 6, 2, 1, 0, 0, 0, time.UTC)
	date := LocalDate(now, -74)
	if got := date.Format("2006-01-02"); got != "2024-06-01" {
		t.Fatalf("LocalDate = %s, want 2024-06-01", got)
	}
}

func TestInitAtUsesDateButKeepsTimestamp(t *testing.T) {
	now := time.Date(2024, 6, 2, 1, 0, 0, 0, time.UTC)
	date := LocalDate(now, -74)
	c := InitAt(now, date, 40.7, -74)

	if !c.Time.Time.Equal(now) {
		t.Fatalf("Calc time = %s, want %s", c.Time.Time, now)
	}
	noon, err := c.GetTime("sun.solar_noon")
	if err != nil {
		t.Fatalf("GetTime(sun.solar_noon): %v", err)
	}
	if got := noon.UTC().Format("2006-01-02"); got != "2024-06-01" {
		t.Fatalf("solar noon date = %s, want 2024-06-01", got)
	}
}

func TestDayLengthReportsPolarConditions(t *testing.T) {
	// Svalbard: the sun does not cross the horizon in midsummer or midwinter.
	summer := time.Date(2024, 6, 21, 0, 0, 0, 0, time.UTC)
	midnightSun := InitAt(summer, summer, 78.22, 15.65)
	if midnightSun.Day.Length != 24*time.Hour {
		t.Fatalf("midnight sun length = %s, want 24h", midnightSun.Day.Length)
	}
	if midnightSun.Day.LengthHR != "24h 00m" {
		t.Fatalf("midnight sun length_hr = %q, want %q", midnightSun.Day.LengthHR, "24h 00m")
	}
	if rise, ok := midnightSun.Sun["rise"]; !ok {
		t.Fatal("midnight sun has no next sunrise")
	} else if !rise.After(summer) {
		t.Fatalf("next sunrise %s is not after %s", rise, summer)
	}

	winter := time.Date(2024, 12, 21, 0, 0, 0, 0, time.UTC)
	polarNight := InitAt(winter, winter, 78.22, 15.65)
	if polarNight.Day.Length != 0 {
		t.Fatalf("polar night length = %s, want 0", polarNight.Day.Length)
	}
	if polarNight.Day.LengthHR != "0h 00m" {
		t.Fatalf("polar night length_hr = %q, want %q", polarNight.Day.LengthHR, "0h 00m")
	}
	if rise, ok := polarNight.Sun["rise"]; !ok {
		t.Fatal("polar night has no next sunrise")
	} else if !rise.After(winter) {
		t.Fatalf("next sunrise %s is not after %s", rise, winter)
	}
}

func TestDayLengthMatchesRiseAndSet(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := InitAt(date, date, 52.52, 13.4)

	want := c.Sun["set"].Sub(c.Sun["rise"])
	if c.Day.Length != want {
		t.Fatalf("length = %s, want %s", c.Day.Length, want)
	}
	if c.Day.LengthHR != "16h 29m" {
		t.Fatalf("length_hr = %q, want %q", c.Day.LengthHR, "16h 29m")
	}
}

func TestAllEventsHaveNextOccurrence(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := InitAt(date, date, 52.52, 13.4)

	if len(c.Sun) != len(validSunEvents) {
		t.Fatalf("sun has %d events, want %d", len(c.Sun), len(validSunEvents))
	}
	if len(c.Moon) != len(validMoonEvents) {
		t.Fatalf("moon has %d events, want %d", len(c.Moon), len(validMoonEvents))
	}
	for key, at := range c.Sun {
		if at.IsZero() {
			t.Fatalf("sun.%s is zero", key)
		}
	}
	for key, at := range c.Moon {
		if at.IsZero() {
			t.Fatalf("moon.%s is zero", key)
		}
	}
	for _, key := range []string{"night", "night_end"} {
		if at := c.Sun[key]; !at.After(date) {
			t.Fatalf("next sun.%s = %s is not after %s", key, at, date)
		}
	}
}

func TestPolarSunCatalogComplete(t *testing.T) {
	date := time.Date(2024, 12, 9, 0, 0, 0, 0, time.UTC)
	for _, lat := range []float64{90, 89.9, -90, -89.9} {
		t.Run(fmt.Sprintf("lat %.1f", lat), func(t *testing.T) {
			c := Init(date, lat, 0)
			if len(c.Sun) != len(validSunEvents) {
				t.Fatalf("sun has %d events, want %d", len(c.Sun), len(validSunEvents))
			}
			for key := range validSunEvents {
				at, ok := c.Sun[key]
				if !ok {
					t.Fatalf("sun.%s is unavailable", key)
				}
				if at.IsZero() {
					t.Fatalf("sun.%s is zero", key)
				}
			}
			for _, key := range []string{"rise", "set"} {
				if at := c.Sun[key]; !at.After(date) {
					t.Fatalf("sun.%s = %s is not after %s", key, at, date)
				}
			}
		})
	}
}

func TestCachedNextEventsMatchIndividualRuns(t *testing.T) {
	const lat, lon = 52.52, 13.4
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	const days = 14

	forward := make([]Calc, days)
	for i := range forward {
		forward[i] = Init(start.AddDate(0, 0, i), lat, lon)
	}
	// Re-run backwards so the next-event cache is consulted out of order. Every
	// day must still produce the same values as an uncached run.
	for i := days - 1; i >= 0; i-- {
		got := Init(start.AddDate(0, 0, i), lat, lon)
		if !reflect.DeepEqual(got.Sun, forward[i].Sun) {
			t.Fatalf("day %d sun events changed after cache reuse", i)
		}
		if !reflect.DeepEqual(got.Moon, forward[i].Moon) {
			t.Fatalf("day %d moon events changed after cache reuse", i)
		}
		if !reflect.DeepEqual(got.Season, forward[i].Season) {
			t.Fatalf("day %d season events changed after cache reuse", i)
		}
	}
}

func TestCachesAreBounded(t *testing.T) {
	now := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	nextEventCache.Lock()
	oldNext := nextEventCache.values
	nextEventCache.values = make(map[string]nextEventCacheValue)
	nextEventCache.Unlock()
	t.Cleanup(func() {
		nextEventCache.Lock()
		nextEventCache.values = oldNext
		nextEventCache.Unlock()
	})
	for i := 0; i < maxCachedNextEvents+10; i++ {
		storeCachedNext(fmt.Sprintf("key-%d", i), now, now.Add(time.Hour))
	}
	nextEventCache.Lock()
	nextCount := len(nextEventCache.values)
	nextEventCache.Unlock()
	if nextCount > maxCachedNextEvents {
		t.Fatalf("next-event cache holds %d entries, want at most %d", nextCount, maxCachedNextEvents)
	}

	seasonEventsCache.Lock()
	oldSeason := seasonEventsCache.values
	seasonEventsCache.values = make(map[seasonEventCacheKey]seasonEventCacheValue)
	seasonEventsCache.Unlock()
	t.Cleanup(func() {
		seasonEventsCache.Lock()
		seasonEventsCache.values = oldSeason
		seasonEventsCache.Unlock()
	})
	for i := 0; i < maxCachedSeasonEvents+10; i++ {
		cachedSeasonEvent(2, i, 2024, func() (time.Time, bool) {
			return now, true
		})
	}
	seasonEventsCache.Lock()
	seasonCount := len(seasonEventsCache.values)
	seasonEventsCache.Unlock()
	if seasonCount > maxCachedSeasonEvents {
		t.Fatalf("season cache holds %d entries, want at most %d", seasonCount, maxCachedSeasonEvents)
	}
}

func TestGetTimeReportsNextOccurrences(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := InitAt(date, date, 52.52, 13.4)

	if at, err := c.GetTime("sun.night"); err != nil {
		t.Fatalf("GetTime(sun.night) error: %v", err)
	} else if !at.Equal(c.Sun["night"]) {
		t.Fatalf("GetTime(sun.night) = %s, want %s", at, c.Sun["night"])
	}
	if _, err := (Calc{}).GetTime("sun.dawn"); !errors.Is(err, ErrEventUnavailable) {
		t.Fatalf("GetTime on an empty Calc error = %v, want ErrEventUnavailable", err)
	}
	if _, err := c.GetTime("sun.dawn"); err != nil {
		t.Fatalf("GetTime(sun.dawn) error = %v, want nil", err)
	}
}

func TestEventSelectors(t *testing.T) {
	selectors := EventSelectors()
	wantCount := len(validSunEvents) + len(validMoonEvents) + len(validSeasonEvents)
	if len(selectors) != wantCount {
		t.Fatalf("EventSelectors returned %d selectors, want %d", len(selectors), wantCount)
	}
	if !sort.StringsAreSorted(selectors) {
		t.Fatalf("EventSelectors is not sorted: %v", selectors)
	}
	for _, selector := range selectors {
		if _, _, err := ParseSelector(selector); err != nil {
			t.Fatalf("EventSelectors returned %q: %v", selector, err)
		}
	}
	seen := make(map[string]bool, len(selectors))
	for _, selector := range selectors {
		seen[selector] = true
	}
	if !seen["sun.night"] || !seen["moon.rise"] || !seen["season.winter_solstice"] {
		t.Fatalf("EventSelectors is missing catalog entries: %v", selectors)
	}
}

func TestBlueHourBracketsGoldenHourAndCivilTwilight(t *testing.T) {
	const lat, lon = 52.52, 13.4
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, lat, lon)

	blueHour, ok := c.Sun["blue_hour"]
	if !ok {
		t.Fatal("sun.blue_hour is unavailable")
	}
	blueHourEnd, ok := c.Sun["blue_hour_end"]
	if !ok {
		t.Fatal("sun.blue_hour_end is unavailable")
	}

	// Evening blue hour runs from golden hour to civil dusk; the morning one
	// from civil dawn to sunrise.
	if !blueHour.After(c.Sun["golden_hour"]) || !blueHour.Before(c.Sun["dusk"]) {
		t.Fatalf("sun.blue_hour %s is not between golden hour and dusk", blueHour)
	}
	if !blueHourEnd.After(c.Sun["dawn"]) || !blueHourEnd.Before(c.Sun["rise"]) {
		t.Fatalf("sun.blue_hour_end %s is not between dawn and sunrise", blueHourEnd)
	}

	for _, at := range []time.Time{blueHour, blueHourEnd} {
		altitude := suncalc.GetPosition(at, lat, lon).Altitude * 180 / math.Pi
		if math.Abs(altitude-blueHourAngle) > 0.01 {
			t.Fatalf("blue hour altitude = %.4f, want %.1f", altitude, blueHourAngle)
		}
	}
}

func TestBlueHourNextInPolarConditions(t *testing.T) {
	tests := []struct {
		name string
		date time.Time
	}{
		{name: "midnight sun", date: time.Date(2024, 6, 21, 0, 0, 0, 0, time.UTC)},
		{name: "polar night", date: time.Date(2024, 12, 21, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Init(tc.date, 78.22, 15.65)
			for _, key := range []string{"blue_hour", "blue_hour_end"} {
				at, ok := c.Sun[key]
				if !ok {
					t.Fatalf("sun.%s is unavailable", key)
				}
				if !at.After(tc.date) {
					t.Fatalf("sun.%s = %s is not after %s", key, at, tc.date)
				}
			}
		})
	}
}

func TestMoonCulminations(t *testing.T) {
	const lat, lon = 52.52, 13.4
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, lat, lon)

	transit, ok := c.Moon["transit"]
	if !ok {
		t.Fatal("moon.transit is unavailable")
	}
	nadir, ok := c.Moon["nadir"]
	if !ok {
		t.Fatal("moon.nadir is unavailable")
	}
	for name, at := range map[string]time.Time{"transit": transit, "nadir": nadir} {
		if at.Before(date) || !at.Before(date.Add(24*time.Hour)) {
			t.Fatalf("moon.%s %s is outside %s", name, at, date.Format("2006-01-02"))
		}
	}

	altitude := func(at time.Time) float64 {
		return suncalc.GetMoonPosition(at, lat, lon).Altitude
	}
	if altitude(transit) <= altitude(transit.Add(time.Minute)) ||
		altitude(transit) <= altitude(transit.Add(-time.Minute)) {
		t.Fatalf("moon.transit %s is not a local maximum", transit)
	}
	if altitude(nadir) >= altitude(nadir.Add(time.Minute)) ||
		altitude(nadir) >= altitude(nadir.Add(-time.Minute)) {
		t.Fatalf("moon.nadir %s is not a local minimum", nadir)
	}

	// The culmination must also be the global extreme of the sampled day.
	for at := date; at.Before(date.Add(24 * time.Hour)); at = at.Add(10 * time.Minute) {
		if got := altitude(at); got > altitude(transit)+1e-4 {
			t.Fatalf("altitude at %s exceeds moon.transit %s", at, transit)
		}
		if got := altitude(at); got < altitude(nadir)-1e-4 {
			t.Fatalf("altitude at %s falls below moon.nadir %s", at, nadir)
		}
	}

	diff := transit.Sub(nadir)
	if diff < 0 {
		diff = -diff
	}
	if diff < 11*time.Hour || diff > 14*time.Hour {
		t.Fatalf("transit and nadir are %s apart, want roughly half a lunar day", diff)
	}
}

func TestNextSeasonUsesUpcomingInstants(t *testing.T) {
	tests := []struct {
		name string
		now  string
		key  string
		want string
	}{
		{
			name: "before june solstice", now: "2024-06-01T00:00:00Z",
			key: "summer_solstice", want: "2024-06-20T20:51:00Z",
		},
		{
			name: "after june solstice", now: "2024-06-21T00:00:00Z",
			key: "winter_solstice", want: "2024-12-21T09:21:00Z",
		},
		{
			name: "summer solstice after june", now: "2024-06-21T00:00:00Z",
			key: "summer_solstice", want: "2025-06-21T02:42:00Z",
		},
		{
			name: "winter solstice", now: "2024-06-01T00:00:00Z",
			key: "winter_solstice", want: "2024-12-21T09:21:00Z",
		},
		{
			name: "autumn equinox", now: "2024-06-01T00:00:00Z",
			key: "autumn_equinox", want: "2024-09-22T12:44:00Z",
		},
		{
			name: "next spring equinox", now: "2024-06-01T00:00:00Z",
			key: "spring_equinox", want: "2025-03-20T09:01:00Z",
		},
		{
			name: "before september equinox", now: "2024-06-21T00:00:00Z",
			key: "equinox", want: "2024-09-22T12:44:00Z",
		},
		{
			name: "after september equinox", now: "2024-09-23T00:00:00Z",
			key: "equinox", want: "2025-03-20T09:01:00Z",
		},
		{
			name: "after december solstice", now: "2024-12-22T00:00:00Z",
			key: "summer_solstice", want: "2025-06-21T02:42:00Z",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339, tc.want)
			if err != nil {
				t.Fatal(err)
			}

			c := Init(now, 52.52, 13.4)
			at, ok := c.Season[tc.key]
			if !ok {
				t.Fatalf("season.%s is unavailable", tc.key)
			}
			if at.Before(now) {
				t.Fatalf("season.%s = %s is not upcoming from %s", tc.key, at, now)
			}
			if diff := at.Sub(want); diff < -15*time.Minute || diff > 15*time.Minute {
				t.Fatalf("season.%s = %s, known %s (diff %s)", tc.key, at, want, diff)
			}
		})
	}
}

func TestSeasonAlwaysPresent(t *testing.T) {
	tests := []struct {
		name string
		date time.Time
		lat  float64
		lon  float64
	}{
		{name: "ordinary day", date: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC), lat: 52.52, lon: 13.4},
		{name: "september equinox", date: time.Date(2024, 9, 22, 0, 0, 0, 0, time.UTC), lat: 52.52, lon: 13.4},
		{name: "polar night", date: time.Date(2024, 12, 21, 0, 0, 0, 0, time.UTC), lat: 78.22, lon: 15.65},
		{name: "leap day", date: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), lat: -33.87, lon: 151.21},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Init(tc.date, tc.lat, tc.lon)
			for key := range validSeasonEvents {
				at, ok := c.Season[key]
				if !ok {
					t.Fatalf("season.%s is unavailable on %s", key, tc.date.Format("2006-01-02"))
				}
				if !at.After(tc.date) {
					t.Fatalf("season.%s = %s is not upcoming from %s", key, at, tc.date)
				}
			}
		})
	}
}

func TestSeasonIsLocationIndependent(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	equator := Init(date, 0, 0)
	svalbard := Init(date, 78.22, 15.65)

	for key := range validSeasonEvents {
		if !equator.Season[key].Equal(svalbard.Season[key]) {
			t.Fatalf(
				"season.%s differs by location: %s vs %s",
				key, equator.Season[key], svalbard.Season[key],
			)
		}
	}
}

func TestGetTimeReturnsNextSeason(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, 52.52, 13.4)
	for key := range validSeasonEvents {
		at, err := c.GetTime("season." + key)
		if err != nil {
			t.Fatalf("GetTime(season.%s): %v", key, err)
		}
		if !at.Equal(c.Season[key]) {
			t.Fatalf("GetTime(season.%s) = %s, want %s", key, at, c.Season[key])
		}
	}
}

func TestCrossQuarterLongitudes(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, 52.52, 13.4)

	targets := map[string]float64{
		"cross_quarter_spring": 45,
		"cross_quarter_summer": 135,
		"cross_quarter_autumn": 225,
		"cross_quarter_winter": 315,
	}
	for key, target := range targets {
		at, ok := c.Season[key]
		if !ok {
			t.Fatalf("season.%s is unavailable", key)
		}
		if !at.After(date) {
			t.Fatalf("season.%s = %s is not upcoming", key, at)
		}
		longitude := math.Mod(solarLongitude(at)/radPerDegree, 360)
		if longitude < 0 {
			longitude += 360
		}
		if diff := math.Abs(longitude - target); diff > 0.01 && math.Abs(diff-360) > 0.01 {
			t.Fatalf("season.%s longitude = %.4f, want %.0f", key, longitude, target)
		}
	}
}

func TestApsisEventsMatchKnownInstants(t *testing.T) {
	tests := []struct {
		name  string
		start string
		key   string
		want  string
	}{
		{
			name: "perihelion 2024", start: "2024-01-01T00:00:00Z",
			key: "perihelion", want: "2024-01-03T00:39:00Z",
		},
		{
			name: "aphelion 2024", start: "2024-06-01T00:00:00Z",
			key: "aphelion", want: "2024-07-05T05:06:00Z",
		},
		{
			name: "perihelion 2025", start: "2025-01-01T00:00:00Z",
			key: "perihelion", want: "2025-01-04T13:28:00Z",
		},
		{
			name: "aphelion 2025", start: "2025-06-01T00:00:00Z",
			key: "aphelion", want: "2025-07-03T21:55:00Z",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start, err := time.Parse(time.RFC3339, tc.start)
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339, tc.want)
			if err != nil {
				t.Fatal(err)
			}

			c := Init(start, 52.52, 13.4)
			at, ok := c.Season[tc.key]
			if !ok {
				t.Fatalf("season.%s is unavailable", tc.key)
			}
			if !at.After(start) {
				t.Fatalf("season.%s = %s is not upcoming from %s", tc.key, at, start)
			}
			if diff := at.Sub(want); diff < -6*time.Hour || diff > 6*time.Hour {
				t.Fatalf("season.%s = %s, known %s (diff %s)", tc.key, at, want, diff)
			}

			distance := earthSunDistance(at)
			for _, offset := range []time.Duration{-6 * time.Hour, 6 * time.Hour} {
				other := earthSunDistance(at.Add(offset))
				if tc.key == "perihelion" && other < distance {
					t.Fatalf("season.perihelion %s is not a distance minimum", at)
				}
				if tc.key == "aphelion" && other > distance {
					t.Fatalf("season.aphelion %s is not a distance maximum", at)
				}
			}
		})
	}
}

func TestApsisEventsAreHalfAYearApart(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, 52.52, 13.4)

	perihelion := c.Season["perihelion"]
	aphelion := c.Season["aphelion"]
	if perihelion.IsZero() || aphelion.IsZero() {
		t.Fatal("apsis events are unavailable")
	}
	separation := aphelion.Sub(perihelion)
	if separation < 0 {
		separation = -separation
	}
	if separation < 175*24*time.Hour || separation > 190*24*time.Hour {
		t.Fatalf("perihelion and aphelion are %s apart, want roughly half a year", separation)
	}
}

func TestSeasonEventMonths(t *testing.T) {
	months := map[string]time.Month{
		"spring_equinox":       time.March,
		"summer_solstice":      time.June,
		"autumn_equinox":       time.September,
		"winter_solstice":      time.December,
		"cross_quarter_winter": time.February,
		"cross_quarter_spring": time.May,
		"cross_quarter_summer": time.August,
		"cross_quarter_autumn": time.November,
		"perihelion":           time.January,
		"aphelion":             time.July,
	}
	for _, year := range []int{2000, 2024, 2050} {
		t.Run(fmt.Sprint(year), func(t *testing.T) {
			start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
			c := Init(start, 52.52, 13.4)
			for key, month := range months {
				at, ok := c.Season[key]
				if !ok {
					t.Fatalf("season.%s is unavailable from %d", key, year)
				}
				if at.Month() != month {
					t.Fatalf("season.%s = %s, want month %s", key, at, month)
				}
			}
		})
	}
}

func TestNextSeasonAcrossYearBoundary(t *testing.T) {
	now := time.Date(2024, 12, 31, 23, 59, 0, 0, time.UTC)
	c := Init(now, 52.52, 13.4)

	for key, at := range c.Season {
		if !at.After(now) {
			t.Fatalf("season.%s = %s is not upcoming from %s", key, at, now)
		}
		if at.After(now.AddDate(1, 0, 2)) {
			t.Fatalf("season.%s = %s is more than a year away", key, at)
		}
	}
	if got := c.Season["spring_equinox"].Year(); got != 2025 {
		t.Fatalf("next spring equinox is in %d, want 2025", got)
	}
	if got := c.Season["summer_solstice"].Month(); got != time.June {
		t.Fatalf("next solstice is in %s, want June", got)
	}
}

func TestMoonPhasesMatchKnownInstants(t *testing.T) {
	tests := []struct {
		date string
		key  string
		want string
	}{
		{date: "20240606", key: "new", want: "2024-06-06T12:38:00Z"},
		{date: "20240614", key: "first_quarter", want: "2024-06-14T05:18:00Z"},
		{date: "20240622", key: "full", want: "2024-06-22T01:08:00Z"},
		{date: "20240628", key: "last_quarter", want: "2024-06-28T21:53:00Z"},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339, tc.want)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			at, ok := c.Moon[tc.key]
			if !ok {
				t.Fatalf("moon.%s is unavailable on %s", tc.key, tc.date)
			}
			if diff := at.Sub(want); diff < -15*time.Minute || diff > 15*time.Minute {
				t.Fatalf("moon.%s = %s, known %s (diff %s)", tc.key, at, want, diff)
			}
		})
	}
}

func TestMoonApsidesMatchKnownInstants(t *testing.T) {
	tests := []struct {
		date string
		key  string
		want string
	}{
		{date: "20240627", key: "perigee", want: "2024-06-27T11:31:00Z"},
		{date: "20240614", key: "apogee", want: "2024-06-14T13:35:00Z"},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339, tc.want)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			at, ok := c.Moon[tc.key]
			if !ok {
				t.Fatalf("moon.%s is unavailable on %s", tc.key, tc.date)
			}
			if diff := at.Sub(want); diff < -15*time.Minute || diff > 15*time.Minute {
				t.Fatalf("moon.%s = %s, known %s (diff %s)", tc.key, at, want, diff)
			}
		})
	}

	perigee := Init(time.Date(2024, 6, 27, 0, 0, 0, 0, time.UTC), 52.52, 13.4)
	apogee := Init(time.Date(2024, 6, 14, 0, 0, 0, 0, time.UTC), 52.52, 13.4)
	_, _, perigeeDistance := lunarPosition(perigee.Moon["perigee"])
	_, _, apogeeDistance := lunarPosition(apogee.Moon["apogee"])
	if perigeeDistance >= apogeeDistance {
		t.Fatalf("perigee distance %.0f is not below apogee %.0f", perigeeDistance, apogeeDistance)
	}
}

func TestLunarEclipseContacts(t *testing.T) {
	tests := []struct {
		name string
		date string
		want map[string]string
		next []string
	}{
		{
			name: "total",
			date: "20250314",
			want: map[string]string{
				"eclipse_penumbral_start": "2025-03-14T03:57:00Z",
				"eclipse_umbral_start":    "2025-03-14T05:09:00Z",
				"eclipse_total_start":     "2025-03-14T06:26:00Z",
				"eclipse_maximum":         "2025-03-14T06:58:00Z",
				"eclipse_total_end":       "2025-03-14T07:31:00Z",
				"eclipse_umbral_end":      "2025-03-14T08:48:00Z",
				"eclipse_penumbral_end":   "2025-03-14T10:00:00Z",
			},
		},
		{
			name: "partial",
			date: "20240918",
			want: map[string]string{
				"eclipse_penumbral_start": "2024-09-18T00:41:00Z",
				"eclipse_umbral_start":    "2024-09-18T02:12:00Z",
				"eclipse_maximum":         "2024-09-18T02:44:00Z",
				"eclipse_umbral_end":      "2024-09-18T03:16:00Z",
				"eclipse_penumbral_end":   "2024-09-18T04:47:00Z",
			},
			next: []string{"eclipse_total_start", "eclipse_total_end"},
		},
		{
			name: "penumbral",
			date: "20240325",
			want: map[string]string{
				"eclipse_penumbral_start": "2024-03-25T04:53:00Z",
				"eclipse_maximum":         "2024-03-25T07:12:00Z",
				"eclipse_penumbral_end":   "2024-03-25T09:32:00Z",
			},
			next: []string{
				"eclipse_umbral_start", "eclipse_umbral_end",
				"eclipse_total_start", "eclipse_total_end",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			for key, want := range tc.want {
				known, err := time.Parse(time.RFC3339, want)
				if err != nil {
					t.Fatal(err)
				}
				at, ok := c.Moon[key]
				if !ok {
					t.Fatalf("moon.%s is unavailable on %s", key, tc.date)
				}
				if diff := at.Sub(known); diff < -15*time.Minute || diff > 15*time.Minute {
					t.Fatalf("moon.%s = %s, known %s (diff %s)", key, at, known, diff)
				}
			}
			for _, key := range tc.next {
				at, ok := c.Moon[key]
				if !ok {
					t.Fatalf("moon.%s has no next occurrence", key)
				}
				if !at.After(date.Add(24 * time.Hour)) {
					t.Fatalf("moon.%s = %s is not a future occurrence", key, at)
				}
			}
		})
	}

	ordinaryDate := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	ordinary := Init(ordinaryDate, 52.52, 13.4)
	for key := range validMoonEvents {
		if !strings.HasPrefix(key, "eclipse_") {
			continue
		}
		at, ok := ordinary.Moon[key]
		if !ok {
			t.Fatalf("moon.%s has no next occurrence", key)
		}
		if !at.After(ordinaryDate) {
			t.Fatalf("moon.%s = %s is not a future occurrence", key, at)
		}
	}
}

func TestLunarLibrationExtremes(t *testing.T) {
	tests := []struct {
		date    string
		key     string
		minimum bool
	}{
		{date: "20240608", key: "libration_longitude_max"},
		{date: "20240608", key: "libration_latitude_min", minimum: true},
		{date: "20240620", key: "libration_longitude_min", minimum: true},
		{date: "20240622", key: "libration_latitude_max"},
	}
	for _, tc := range tests {
		t.Run(tc.key+"/"+tc.date, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			at, ok := c.Moon[tc.key]
			if !ok {
				t.Fatalf("moon.%s is unavailable on %s", tc.key, tc.date)
			}
			value := func(at time.Time) float64 {
				longitude, latitude := moonLibration(at)
				if strings.Contains(tc.key, "longitude") {
					return longitude
				}
				return latitude
			}
			center := value(at)
			for _, offset := range []time.Duration{-time.Hour, time.Hour} {
				other := value(at.Add(offset))
				if tc.minimum && other < center {
					t.Fatalf("moon.%s %s is not a local minimum", tc.key, at)
				}
				if !tc.minimum && other > center {
					t.Fatalf("moon.%s %s is not a local maximum", tc.key, at)
				}
			}
		})
	}
}

func TestExpandSelector(t *testing.T) {
	tests := []struct {
		source string
		count  int
	}{
		{source: "sun", count: len(validSunEvents)},
		{source: "moon", count: len(validMoonEvents)},
		{source: "season", count: len(validSeasonEvents)},
		{source: "Sun", count: len(validSunEvents)},
	}
	for _, tc := range tests {
		t.Run(tc.source, func(t *testing.T) {
			expanded, err := ExpandSelector(tc.source)
			if err != nil {
				t.Fatalf("ExpandSelector(%q) error: %v", tc.source, err)
			}
			if len(expanded) != tc.count {
				t.Fatalf("ExpandSelector(%q) returned %d selectors, want %d", tc.source, len(expanded), tc.count)
			}
			prefix := strings.ToLower(tc.source) + "."
			for _, selector := range expanded {
				if !strings.HasPrefix(selector, prefix) {
					t.Fatalf("ExpandSelector(%q) returned %q", tc.source, selector)
				}
			}
		})
	}

	concrete, err := ExpandSelector("Sun.dawn")
	if err != nil {
		t.Fatal(err)
	}
	if len(concrete) != 1 || concrete[0] != "Sun.dawn" {
		t.Fatalf("concrete expansion = %v", concrete)
	}
	if _, err := ExpandSelector("mars"); err == nil {
		t.Fatal("ExpandSelector(mars) succeeded, want error")
	}

	expanded, err := ExpandSelectors([]string{"sun", "sun", "sun.dawn"})
	if err != nil {
		t.Fatal(err)
	}
	if len(expanded) != len(validSunEvents) {
		t.Fatalf("deduplicated expansion has %d selectors, want %d", len(expanded), len(validSunEvents))
	}
}

func TestMoonNodes(t *testing.T) {
	tests := []struct {
		date  string
		key   string
		north bool
	}{
		{date: "20240602", key: "node_north", north: true},
		{date: "20240615", key: "node_south"},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			at, ok := c.Moon[tc.key]
			if !ok {
				t.Fatalf("moon.%s is unavailable on %s", tc.key, tc.date)
			}
			before := lunarLatitude(at.Add(-time.Minute))
			after := lunarLatitude(at.Add(time.Minute))
			if tc.north && !(before < 0 && after > 0) {
				t.Fatalf("moon.%s is not an ascending node: %.6f -> %.6f", tc.key, before, after)
			}
			if !tc.north && !(before > 0 && after < 0) {
				t.Fatalf("moon.%s is not a descending node: %.6f -> %.6f", tc.key, before, after)
			}
		})
	}
}

func TestMoonDeclinationExtrema(t *testing.T) {
	tests := []struct {
		date    string
		key     string
		minimum bool
	}{
		{date: "20240607", key: "declination_max"},
		{date: "20240622", key: "declination_min", minimum: true},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			at, ok := c.Moon[tc.key]
			if !ok {
				t.Fatalf("moon.%s is unavailable on %s", tc.key, tc.date)
			}
			center := lunarDeclination(at)
			for _, offset := range []time.Duration{-time.Hour, time.Hour} {
				other := lunarDeclination(at.Add(offset))
				if tc.minimum && other < center {
					t.Fatalf("moon.%s %s is not a local minimum", tc.key, at)
				}
				if !tc.minimum && other > center {
					t.Fatalf("moon.%s %s is not a local maximum", tc.key, at)
				}
			}
		})
	}
}

func TestSolarEclipseContacts(t *testing.T) {
	tests := []struct {
		name    string
		date    string
		want    map[string]string
		central bool
	}{
		{
			name: "total", date: "20240408",
			want: map[string]string{
				"eclipse_partial_start": "2024-04-08T15:42:00Z",
				"eclipse_central_start": "2024-04-08T16:42:00Z",
				"eclipse_maximum":       "2024-04-08T18:17:00Z",
				"eclipse_central_end":   "2024-04-08T19:52:00Z",
				"eclipse_partial_end":   "2024-04-08T20:52:00Z",
			},
			central: true,
		},
		{
			name: "annular", date: "20241002",
			want: map[string]string{
				"eclipse_partial_start": "2024-10-02T15:42:00Z",
				"eclipse_central_start": "2024-10-02T16:50:00Z",
				"eclipse_maximum":       "2024-10-02T18:45:00Z",
				"eclipse_central_end":   "2024-10-02T20:39:00Z",
				"eclipse_partial_end":   "2024-10-02T21:47:00Z",
			},
			central: true,
		},
		{
			name: "partial", date: "20250329",
			want: map[string]string{
				"eclipse_partial_start": "2025-03-29T08:50:00Z",
				"eclipse_maximum":       "2025-03-29T10:47:00Z",
				"eclipse_partial_end":   "2025-03-29T12:43:00Z",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			date, err := time.Parse("20060102", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			c := Init(date, 52.52, 13.4)
			for key, want := range tc.want {
				known, err := time.Parse(time.RFC3339, want)
				if err != nil {
					t.Fatal(err)
				}
				at, ok := c.Sun[key]
				if !ok {
					t.Fatalf("sun.%s is unavailable on %s", key, tc.date)
				}
				if diff := at.Sub(known); diff < -15*time.Minute || diff > 15*time.Minute {
					t.Fatalf("sun.%s = %s, known %s (diff %s)", key, at, known, diff)
				}
				if !c.IsDaily("sun." + key) {
					t.Fatalf("sun.%s was not marked as today's event", key)
				}
			}
			for _, key := range []string{"eclipse_central_start", "eclipse_central_end"} {
				if got := c.IsDaily("sun." + key); got != tc.central {
					t.Fatalf("sun.%s daily = %v, want %v", key, got, tc.central)
				}
			}
		})
	}
}

func TestSolarEclipseNextOccurrence(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := Init(date, 52.52, 13.4)
	for key := range validSunEvents {
		if !strings.HasPrefix(key, "eclipse_") {
			continue
		}
		at, ok := c.Sun[key]
		if !ok {
			t.Fatalf("sun.%s has no occurrence", key)
		}
		if at.Before(date) {
			t.Fatalf("sun.%s = %s is before %s", key, at, date)
		}
	}
}
