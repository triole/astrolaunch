package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"testing"
	"time"
)

func TestRunFailsOnEventResolutionError(t *testing.T) {
	tests := []struct {
		name string
		at   string
		sun  map[string]time.Time
	}{
		{
			name: "unavailable event",
			at:   "sun.rise",
			sun:  map[string]time.Time{"rise": {}},
		},
		{
			name: "unknown event",
			at:   "sun.nope",
			sun:  map[string]time.Time{},
		},
		{
			name: "empty selector",
			at:   "",
			sun:  map[string]time.Time{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			la := Launch{
				Conf: conf.Conf{Content: conf.ConfContent{
					Operations: []conf.Operation{{
						Name:  "op",
						At:    tc.at,
						Range: conf.Range{Pre: "1m", Post: "1m"},
						Exec:  [][]string{{"echo", "x"}},
					}},
				}},
				Calc: calc.Calc{Sun: tc.sun},
				Lg:   testLogger(t),
			}

			if code := la.Run(); code != 1 {
				t.Fatalf("Run() = %d, want 1 for %s", code, tc.name)
			}
		})
	}
}
