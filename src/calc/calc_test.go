package calc

import (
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
