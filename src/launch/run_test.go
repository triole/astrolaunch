package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/logger"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunForceExecutesUnmatchedOperation(t *testing.T) {
	var buf strings.Builder
	lg, err := logger.NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	la := Launch{
		Conf: conf.Conf{
			DryRun: true,
			Content: conf.ConfContent{
				Operations: []conf.Operation{{
					Name:   "forced",
					Events: []string{"sun.dawn"},
					Range:  conf.Range{Pre: "1m", Post: "1m"},
					Exec:   [][]string{{"echo", "x"}},
				}},
			},
		},
		Calc:  calc.Calc{Sun: map[string]time.Time{"dawn": time.Now().Add(-time.Hour)}},
		Lg:    lg,
		Force: true,
	}

	if code := la.Run(); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	log := buf.String()
	if !strings.Contains(log, "exec operation forced") {
		t.Fatalf("forced run was not logged clearly:\n%s", log)
	}
	if !strings.Contains(log, "forced=true") {
		t.Fatalf("forced run lacks the forced field:\n%s", log)
	}
	if strings.Contains(log, "skip operation") {
		t.Fatalf("forced run was skipped:\n%s", log)
	}
}

func TestRunForceIgnoresUnavailableEvent(t *testing.T) {
	var buf strings.Builder
	lg, err := logger.NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	la := Launch{
		Conf: conf.Conf{
			DryRun: true,
			Content: conf.ConfContent{
				Operations: []conf.Operation{{
					Name:   "forced",
					Events: []string{"sun.dawn"},
					Range:  conf.Range{Pre: "1m", Post: "1m"},
					Exec:   [][]string{{"echo", "x"}},
				}},
			},
		},
		Calc:  calc.Calc{},
		Lg:    lg,
		Force: true,
	}

	if code := la.Run(); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	log := buf.String()
	if !strings.Contains(log, "exec operation forced") {
		t.Fatalf("forced run was not logged clearly:\n%s", log)
	}
	if strings.Contains(log, "operation failed to resolve event") {
		t.Fatalf("forced run reported an unresolved event as a failure:\n%s", log)
	}
}

func TestWaitAndRunForceDoesNotWait(t *testing.T) {
	var buf strings.Builder
	lg, err := logger.NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	la := Launch{
		Conf: conf.Conf{
			DryRun: true,
			Content: conf.ConfContent{
				Operations: []conf.Operation{{
					Name:   "forced",
					Events: []string{"sun.rise"},
					Range:  conf.Range{Pre: "1m", Post: "1m"},
					Exec:   [][]string{{"echo", "x"}},
				}},
			},
		},
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(time.Hour)}},
		Lg:      lg,
		MaxWait: time.Millisecond,
		Force:   true,
	}

	if code := la.WaitAndRun(); code != 0 {
		t.Fatalf("WaitAndRun() = %d, want 0", code)
	}
	if !strings.Contains(buf.String(), "exec operation forced") {
		t.Fatalf("forced wait did not run immediately:\n%s", buf.String())
	}
}

func TestRunSharesTriggerAcrossCommands(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	la := Launch{
		Conf: conf.Conf{Content: conf.ConfContent{
			Operations: []conf.Operation{
				{
					Name:   "slow",
					Events: []string{"sun.dawn"},
					Range:  conf.Range{Pre: "1h", Post: "100ms"},
					Exec:   [][]string{{"sh", "-c", "sleep 1"}},
				},
				{
					Name:   "second",
					Events: []string{"sun.dawn"},
					Range:  conf.Range{Pre: "1h", Post: "100ms"},
					Exec: [][]string{{
						"sh", "-c", fmt.Sprintf("printf x > %q", marker),
					}},
				},
			},
		}},
		Calc: calc.Calc{Sun: map[string]time.Time{"dawn": time.Now()}},
		Lg:   testLogger(t),
	}

	if code := la.Run(); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	by, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("second command did not run: %v", err)
	}
	if string(by) != "x" {
		t.Fatalf("second command wrote %q, want %q", by, "x")
	}
}

func TestRunFailsOnEventResolutionError(t *testing.T) {
	tests := []struct {
		name   string
		events []string
		sun    map[string]time.Time
	}{
		{
			name:   "unavailable event",
			events: []string{"sun.rise"},
			sun:    map[string]time.Time{"rise": {}},
		},
		{
			name:   "unknown event",
			events: []string{"sun.nope"},
			sun:    map[string]time.Time{},
		},
		{
			name: "empty selector",
			sun:  map[string]time.Time{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			la := Launch{
				Conf: conf.Conf{Content: conf.ConfContent{
					Operations: []conf.Operation{{
						Name:   "op",
						Events: tc.events,
						Range:  conf.Range{Pre: "1m", Post: "1m"},
						Exec:   [][]string{{"echo", "x"}},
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
					Name:   "solar noon",
					Events: []string{"sun.solar_noon"},
					Range:  conf.Range{Pre: "48h", Post: "48h"},
					Exec:   [][]string{{"echo", "x"}},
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
				Name:   "invalid range",
				Events: []string{"sun.dawn"},
				Range:  conf.Range{Pre: "nope", Post: "1m"},
				Exec:   [][]string{{"echo", "x"}},
			}},
		}},
		Calc: calc.Calc{Sun: map[string]time.Time{"dawn": time.Now()}},
		Lg:   testLogger(t),
	}

	if code := la.Run(); code != 1 {
		t.Fatalf("Run() = %d, want 1 for an invalid range", code)
	}
}
