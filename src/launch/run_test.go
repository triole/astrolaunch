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

func TestRunRefreshesCalcWhenReady(t *testing.T) {
	c := calc.Init(time.Now(), 51.5, -0.1)
	la := Launch{
		Conf: conf.Conf{
			DryRun: true,
			Content: conf.ConfContent{
				Operations: []conf.Operation{{
					Name:  "solar noon",
					At:    "sun.solar_noon",
					Range: conf.Range{Pre: "48h", Post: "48h"},
					Exec:  [][]string{{"echo", "x"}},
				}},
			},
		},
		Calc:      c,
		Lg:        testLogger(t),
		CalcReady: true,
	}

	if code := la.Run(); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
}

func TestRunFailsOnInvalidRange(t *testing.T) {
	la := Launch{
		Conf: conf.Conf{Content: conf.ConfContent{
			Operations: []conf.Operation{{
				Name:  "invalid range",
				At:    "sun.dawn",
				Range: conf.Range{Pre: "nope", Post: "1m"},
				Exec:  [][]string{{"echo", "x"}},
			}},
		}},
		Calc: calc.Calc{Sun: map[string]time.Time{"dawn": time.Now()}},
		Lg:   testLogger(t),
	}

	if code := la.Run(); code != 1 {
		t.Fatalf("Run() = %d, want 1 for an invalid range", code)
	}
}
