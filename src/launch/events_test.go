package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEvaluateOperationMatchesAnyEvent(t *testing.T) {
	now := time.Now()
	la := Launch{
		Conf: conf.Conf{Now: conf.Now{UTC: now}},
		Calc: calc.Calc{Sun: map[string]time.Time{
			"dawn": now.Add(-30 * time.Second),
			"dusk": now.Add(-2 * time.Hour),
		}},
		Lg: testLogger(t),
	}

	outcome := la.evaluateOperation(
		conf.Operation{Events: []string{"sun.dusk", "sun.dawn"}},
		time.Minute, time.Minute,
	)
	if !outcome.Matched {
		t.Fatal("operation did not match although one event fits")
	}
	if outcome.Best.Selector != "sun.dawn" {
		t.Fatalf("matched event = %q, want sun.dawn", outcome.Best.Selector)
	}
	if len(outcome.Statuses) != 2 {
		t.Fatalf("got %d statuses, want 2", len(outcome.Statuses))
	}
}

func TestEvaluateOperationIgnoresUnavailableEvent(t *testing.T) {
	now := time.Now()
	la := Launch{
		Conf: conf.Conf{Now: conf.Now{UTC: now}},
		Calc: calc.Calc{Sun: map[string]time.Time{
			"dawn": now,
			"rise": {},
		}},
		Lg: testLogger(t),
	}

	outcome := la.evaluateOperation(
		conf.Operation{Events: []string{"sun.rise", "sun.dawn"}},
		time.Minute, time.Minute,
	)
	if outcome.Err != nil {
		t.Fatalf("evaluateOperation error: %v", outcome.Err)
	}
	if !outcome.Matched || outcome.Best.Selector != "sun.dawn" {
		t.Fatalf("outcome = %+v, want a match on sun.dawn", outcome)
	}

	outcome = la.evaluateOperation(
		conf.Operation{Events: []string{"sun.rise"}},
		time.Minute, time.Minute,
	)
	if outcome.Err == nil {
		t.Fatal("evaluateOperation succeeded without a resolvable event")
	}
}

func TestRunExecutesOnceWhenSeveralEventsMatch(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "runs")
	now := time.Now()
	la := Launch{
		Conf: conf.Conf{Content: conf.ConfContent{
			Operations: []conf.Operation{{
				Name:   "multi",
				Events: []string{"sun.dawn", "sun.dusk"},
				Range:  conf.Range{Pre: "2h", Post: "2h"},
				Exec: [][]string{{
					"sh", "-c", fmt.Sprintf("printf x >> %q", marker),
				}},
			}},
		}},
		Calc: calc.Calc{Sun: map[string]time.Time{
			"dawn": now,
			"dusk": now,
		}},
		Lg: testLogger(t),
	}

	if code := la.Run(); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	by, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	if string(by) != "x" {
		t.Fatalf("command ran %q times, want once", by)
	}
}

func TestRunTickerMatchesAnyEvent(t *testing.T) {
	la := Launch{
		Calc: calc.Calc{Sun: map[string]time.Time{
			"dawn": time.Now(),
			"rise": {},
		}},
		Lg:      testLogger(t),
		MaxWait: time.Nanosecond,
	}

	_, code := la.runTicker(conf.Operation{
		Name:   "multi",
		Events: []string{"sun.rise", "sun.dawn"},
		Range:  conf.Range{Pre: "1m", Post: "1m"},
	})
	if code != 0 {
		t.Fatalf("runTicker() = %d, want 0 when any event fits", code)
	}
}
