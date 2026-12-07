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
			op:   Operation{Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "empty command",
			op:   Operation{Exec: [][]string{{}}, Range: Range{Pre: "1m", Post: "2h"}},
		},
		{
			name: "invalid pre",
			op:   Operation{Exec: [][]string{{"date"}}, Range: Range{Pre: "nope", Post: "2h"}},
		},
		{
			name: "negative post",
			op:   Operation{Exec: [][]string{{"date"}}, Range: Range{Pre: "1m", Post: "-1m"}},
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
