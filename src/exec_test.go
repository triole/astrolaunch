package main

import (
	"astrolaunch/src/calc"
	"testing"
	"time"
)

func TestValidateExecEvent(t *testing.T) {
	clc := calc.Calc{Sun: map[string]time.Time{
		"dawn":  time.Now(),
		"night": {},
	}}

	tests := []struct {
		name    string
		at      string
		wantErr bool
	}{
		{name: "empty", at: "", wantErr: true},
		{name: "valid", at: "sun.dawn"},
		{name: "unknown source", at: "mars.dawn", wantErr: true},
		{name: "unknown event", at: "sun.nope", wantErr: true},
		{name: "missing source", at: "dawn", wantErr: true},
		{name: "unavailable event", at: "sun.night", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateExecEvent(tc.at, clc)
			if tc.wantErr && err == nil {
				t.Fatalf("validateExecEvent(%q) succeeded, want error", tc.at)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("validateExecEvent(%q) error: %v", tc.at, err)
			}
		})
	}
}

func TestParseMaxWait(t *testing.T) {
	valid := []string{"6h", "1d", "1m"}
	for _, value := range valid {
		dur, err := parseMaxWait(value)
		if err != nil {
			t.Fatalf("parseMaxWait(%q) error: %v", value, err)
		}
		if dur <= 0 {
			t.Fatalf("parseMaxWait(%q) = %s, want positive duration", value, dur)
		}
	}

	invalid := []string{"", "nope", "0", "-1m"}
	for _, value := range invalid {
		if _, err := parseMaxWait(value); err == nil {
			t.Fatalf("parseMaxWait(%q) succeeded, want error", value)
		}
	}
}
