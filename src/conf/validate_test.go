package conf

import "testing"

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

func TestValidateOperationValues(t *testing.T) {
	valid := Operation{
		At:    "sun.dawn",
		Exec:  [][]string{{"date"}},
		Range: Range{Pre: "1m", Post: "2h"},
	}
	if err := validateOperationValues(valid); err != nil {
		t.Fatalf("valid operation error: %v", err)
	}

	tests := []struct {
		name string
		op   Operation
	}{
		{
			name: "no exec",
			op:   Operation{At: "sun.dawn", Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "empty command",
			op:   Operation{At: "sun.dawn", Exec: [][]string{{}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "empty executable",
			op:   Operation{At: "sun.dawn", Exec: [][]string{{""}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "empty at",
			op:   Operation{Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "malformed at",
			op:   Operation{At: "dawn", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "unknown source",
			op:   Operation{At: "mars.dawn", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "unknown event",
			op:   Operation{At: "sun.nope", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "event with wrong case",
			op:   Operation{At: "sun.DAWN", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "empty event",
			op:   Operation{At: "sun.", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "invalid pre",
			op:   Operation{At: "sun.dawn", Exec: [][]string{{"date"}}, Range: Range{Pre: "nope", Post: "2h"}},
		},
		{
			name: "negative post",
			op:   Operation{At: "sun.dawn", Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "-1m"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateOperationValues(tc.op); err == nil {
				t.Fatal("validateOperationValues() succeeded, want error")
			}
		})
	}
}
