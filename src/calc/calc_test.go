package calc

import (
	"errors"
	"testing"
	"time"
)

func TestParseSelector(t *testing.T) {
	valid := []struct {
		input  string
		source string
		event  string
	}{
		{input: "sun.dawn", source: "sun", event: "dawn"},
		{input: "moon.rise", source: "moon", event: "rise"},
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
		"sun.nope", "moon.nope", "sun.DAWN", "sun. dawn",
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
	if _, ok := midnightSun.Sun["rise"]; ok {
		t.Fatal("midnight sun reports a sunrise")
	}

	winter := time.Date(2024, 12, 21, 0, 0, 0, 0, time.UTC)
	polarNight := InitAt(winter, winter, 78.22, 15.65)
	if polarNight.Day.Length != 0 {
		t.Fatalf("polar night length = %s, want 0", polarNight.Day.Length)
	}
	if polarNight.Day.LengthHR != "0h 00m" {
		t.Fatalf("polar night length_hr = %q, want %q", polarNight.Day.LengthHR, "0h 00m")
	}
	if _, ok := polarNight.Sun["rise"]; ok {
		t.Fatal("polar night reports a sunrise")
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

func TestUnavailableEventsAreOmitted(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := InitAt(date, date, 52.52, 13.4) // no astronomical night in June

	if _, ok := c.Sun["night"]; ok {
		t.Fatal("night is reported although it does not occur")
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
}

func TestGetTimeReportsUnavailableEvents(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := InitAt(date, date, 52.52, 13.4)

	if _, err := c.GetTime("sun.night"); !errors.Is(err, ErrEventUnavailable) {
		t.Fatalf("GetTime(sun.night) error = %v, want ErrEventUnavailable", err)
	}
	if _, err := (Calc{}).GetTime("sun.dawn"); !errors.Is(err, ErrEventUnavailable) {
		t.Fatalf("GetTime on an empty Calc error = %v, want ErrEventUnavailable", err)
	}
	if _, err := c.GetTime("sun.dawn"); err != nil {
		t.Fatalf("GetTime(sun.dawn) error = %v, want nil", err)
	}
}
