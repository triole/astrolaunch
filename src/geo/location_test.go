package geo

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseISO6709(t *testing.T) {
	cases := []struct {
		in       string
		lat, lon float64
		ok       bool
	}{
		{"+5230+01322", 52.5, 13 + 22.0/60, true},
		{"-3335+15113", -(33 + 35.0/60), 151 + 13.0/60, true},
		{"+404251-0740023", 40 + 42.0/60 + 51.0/3600, -(74 + 23.0/3600), true},
		{"+9000+18000", 90, 180, true},
		{"-9000-18000", -90, -180, true},
		{"+9001+18000", 0, 0, false},
		{"+5230+18100", 0, 0, false},
		{"+5230", 0, 0, false},
		{"bad", 0, 0, false},
		{"+5230+0132", 0, 0, false},
		{"+5230+01360", 0, 0, false},
	}
	for _, tc := range cases {
		lat, lon, ok := parseISO6709(tc.in)
		if ok != tc.ok {
			t.Errorf("%q: ok=%v, want %v", tc.in, ok, tc.ok)
			continue
		}
		if !ok {
			continue
		}
		if math.Abs(lat-tc.lat) > 1e-9 || math.Abs(lon-tc.lon) > 1e-9 {
			t.Errorf("%q: got %v,%v want %v,%v", tc.in, lat, lon, tc.lat, tc.lon)
		}
	}
}

func TestLookupZoneIn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "zone.tab")
	content := "# comment\n" +
		"DE\t+5230+01322\tEurope/Berlin\n" +
		"US\t+404251-0740023\tAmerica/New_York\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		lat, lon float64
		ok       bool
	}{
		{"Europe/Berlin", 52.5, 13 + 22.0/60, true},
		{"America/New_York", 40 + 42.0/60 + 51.0/3600, -(74 + 23.0/3600), true},
		{"Missing/Zone", 0, 0, false},
	}
	for _, tc := range cases {
		lat, lon, ok, err := lookupZoneIn(path, tc.name)
		if err != nil {
			t.Errorf("%q: unexpected error: %v", tc.name, err)
			continue
		}
		if ok != tc.ok {
			t.Errorf("%q: ok=%v, want %v", tc.name, ok, tc.ok)
			continue
		}
		if ok && (math.Abs(lat-tc.lat) > 1e-9 || math.Abs(lon-tc.lon) > 1e-9) {
			t.Errorf("%q: got %v,%v want %v,%v", tc.name, lat, lon, tc.lat, tc.lon)
		}
	}
}

func TestNormalizeLon(t *testing.T) {
	cases := map[float64]float64{
		0: 0, 180: 180, -180: -180, 210: -150, -210: 150, 360: 0, -360: 0,
	}
	for in, want := range cases {
		if got := normalizeLon(in); math.Abs(got-want) > 1e-9 {
			t.Errorf("normalizeLon(%v)=%v, want %v", in, got, want)
		}
	}
}

func TestFromTimezoneValid(t *testing.T) {
	lat, lon, source, err := FromTimezone()
	if lat < -90 || lat > 90 {
		t.Errorf("latitude %v out of range", lat)
	}
	if lon < -180 || lon > 180 {
		t.Errorf("longitude %v out of range", lon)
	}
	switch {
	case err == nil:
		if source == "" {
			t.Error("empty source")
		}
	case errors.Is(err, ErrNoZoneData):
		// No zone tables (containers, minimal images): the fallback is reported.
		if source != "UTC offset" {
			t.Errorf("source = %q, want UTC offset", source)
		}
		if lat != 0 {
			t.Errorf("fallback latitude = %v, want 0", lat)
		}
	default:
		t.Errorf("FromTimezone error: %v", err)
	}
}

func TestStandardOffsetIgnoresDST(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skipf("no timezone data: %v", err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })

	if got := standardOffset(); got != 3600 {
		t.Fatalf("standardOffset() = %d, want 3600 (CET)", got)
	}
}

func TestLookupZoneInSurfacesScannerErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "zone.tab")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 64*1024+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, ok, err := lookupZoneIn(path, "Europe/Berlin")
	if err == nil {
		t.Fatal("lookupZoneIn succeeded for an unreadable scanner input")
	}
	if ok {
		t.Fatal("lookupZoneIn reported a result despite a scanner error")
	}
}

func TestFromTimezoneSurfacesLookupErrors(t *testing.T) {
	oldTables := zoneTables
	path := filepath.Join(t.TempDir(), "zone.tab")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 64*1024+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	zoneTables = []string{path}
	t.Cleanup(func() { zoneTables = oldTables })
	t.Setenv("TZ", "Europe/Berlin")

	_, _, source, err := FromTimezone()
	if err == nil {
		t.Fatal("FromTimezone did not surface a zone-table read error")
	}
	if source != "UTC offset" {
		t.Fatalf("source = %q, want UTC offset fallback", source)
	}
}
