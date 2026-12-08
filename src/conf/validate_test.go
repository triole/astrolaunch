package conf

import (
	"math"
	"testing"
)

func TestValidateRange(t *testing.T) {
	valid := []string{"1m", "30s", "1h", "0"}
	for _, value := range valid {
		if err := ValidateRange("pre", value); err != nil {
			t.Fatalf("ValidateRange(%q) error: %v", value, err)
		}
	}

	invalid := []string{"", "nope", "-1m"}
	for _, value := range invalid {
		if err := ValidateRange("pre", value); err == nil {
			t.Fatalf("ValidateRange(%q) succeeded, want error", value)
		}
	}
}

func TestValidateLocation(t *testing.T) {
	valid := []struct {
		lat, lon float64
	}{
		{0, 0},
		{51.5, -0.1},
		{-90, -180},
		{90, 180},
	}
	for _, tc := range valid {
		if err := ValidateLocation(tc.lat, tc.lon); err != nil {
			t.Fatalf("ValidateLocation(%v, %v) error: %v", tc.lat, tc.lon, err)
		}
	}

	invalid := []struct {
		lat, lon float64
	}{
		{91, 0},
		{-91, 0},
		{0, 181},
		{0, -181},
		{math.NaN(), 0},
		{0, math.Inf(1)},
	}
	for _, tc := range invalid {
		if err := ValidateLocation(tc.lat, tc.lon); err == nil {
			t.Fatalf("ValidateLocation(%v, %v) succeeded, want error", tc.lat, tc.lon)
		}
	}
}
