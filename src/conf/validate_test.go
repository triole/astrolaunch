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

func TestOperationSelectors(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		want []string
	}{
		{name: "at", op: Operation{At: "sun.dawn"}, want: []string{"sun.dawn"}},
		{
			name: "events",
			op:   Operation{Events: []string{"sun.dawn", "sun.dusk"}},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name: "events win over at",
			op:   Operation{At: "sun.dawn", Events: []string{"sun.dusk"}},
			want: []string{"sun.dusk"},
		},
		{name: "empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.op.Selectors()
			if len(got) != len(tc.want) {
				t.Fatalf("Selectors() = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("Selectors() = %v, want %v", got, tc.want)
				}
			}
		})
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
