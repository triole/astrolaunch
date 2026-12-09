package main

import (
	"testing"
)

func TestValidateExecEvents(t *testing.T) {
	tests := []struct {
		name    string
		events  []string
		wantErr bool
	}{
		{name: "empty", wantErr: true},
		{name: "valid", events: []string{"sun.dawn"}},
		{name: "source", events: []string{"sun"}},
		{name: "moon source", events: []string{"moon"}},
		{name: "unknown source", events: []string{"mars.dawn"}, wantErr: true},
		{name: "unknown event", events: []string{"sun.nope"}, wantErr: true},
		{name: "missing source", events: []string{"dawn"}, wantErr: true},
		{name: "syntactically valid unavailable event", events: []string{"sun.night"}},
		{name: "mixed", events: []string{"sun.night", "sun.dawn"}},
		{name: "one invalid", events: []string{"sun.dawn", "mars.dawn"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateExecEvents(tc.events)
			if tc.wantErr && err == nil {
				t.Fatalf("validateExecEvents(%v) succeeded, want error", tc.events)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("validateExecEvents(%v) error: %v", tc.events, err)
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
