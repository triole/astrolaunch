package calc

import "testing"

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

	invalid := []string{"", "dawn", "mars.dawn", "sun.", ".dawn", "sun.dawn.extra"}
	for _, input := range invalid {
		if _, _, err := ParseSelector(input); err == nil {
			t.Fatalf("ParseSelector(%q) succeeded, want error", input)
		}
	}
}
