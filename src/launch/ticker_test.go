package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/logger"
	"testing"
	"time"
)

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	lg, err := logger.NewLogger("fatal", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	return lg
}

func TestRunTickerTimesOut(t *testing.T) {
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"dawn": time.Now().Add(time.Hour)}},
		Lg:      testLogger(t),
		MaxWait: 10 * time.Millisecond,
	}

	code := la.runTicker(conf.Operation{
		Name:   "test",
		Events: []string{"sun.dawn"},
		Range:  conf.Range{Pre: "1m", Post: "1m"},
	})
	if code != 1 {
		t.Fatalf("runTicker() = %d, want 1 on timeout", code)
	}
}

func TestWaitAndRunWithoutOperations(t *testing.T) {
	la := Launch{Lg: testLogger(t)}
	if code := la.WaitAndRun(); code != 1 {
		t.Fatalf("WaitAndRun() = %d, want 1 without operations", code)
	}
}

func TestRunTickerRunsImmediatelyWhenFits(t *testing.T) {
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"dawn": time.Now()}},
		Lg:      testLogger(t),
		MaxWait: time.Nanosecond,
	}

	code := la.runTicker(conf.Operation{
		Name:   "test",
		Events: []string{"sun.dawn"},
		Range:  conf.Range{Pre: "1m", Post: "1m"},
	})
	if code != 0 {
		t.Fatalf("runTicker() = %d, want 0 when the event already fits", code)
	}
}

func TestInitSetsDefaults(t *testing.T) {
	la := Init(conf.Conf{}, calc.Calc{}, testLogger(t))
	if la.MaxWait != defaultMaxWait {
		t.Fatalf("MaxWait = %s, want %s", la.MaxWait, defaultMaxWait)
	}
	if !la.CalcReady {
		t.Fatal("CalcReady = false, want true")
	}
}

func TestRunTickerWaitsOnUnavailableEvent(t *testing.T) {
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": {}}},
		Lg:      testLogger(t),
		MaxWait: 50 * time.Millisecond,
	}

	start := time.Now()
	code := la.runTicker(conf.Operation{
		Name:   "test",
		Events: []string{"sun.rise"},
		Range:  conf.Range{Pre: "1m", Post: "1m"},
	})
	elapsed := time.Since(start)
	if code != 1 {
		t.Fatalf("runTicker() = %d, want 1 after waiting for an unavailable event", code)
	}
	if elapsed < 40*time.Millisecond {
		t.Fatalf("runTicker() returned after %s, want it to wait for the timeout", elapsed)
	}
}

func TestRunTickerRunsImmediatelyWithCalcReady(t *testing.T) {
	la := Launch{
		Calc:      calc.Init(time.Now(), 51.5, -0.1),
		Lg:        testLogger(t),
		MaxWait:   time.Hour,
		CalcReady: true,
	}

	code := la.runTicker(conf.Operation{
		Name:   "solar noon",
		Events: []string{"sun.solar_noon"},
		Range:  conf.Range{Pre: "48h", Post: "48h"},
	})
	if code != 0 {
		t.Fatalf("runTicker() = %d, want 0", code)
	}
}

func TestRunTickerFailsOnInvalidRange(t *testing.T) {
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"dawn": time.Now()}},
		Lg:      testLogger(t),
		MaxWait: time.Hour,
	}

	code := la.runTicker(conf.Operation{
		Name:   "invalid range",
		Events: []string{"sun.dawn"},
		Range:  conf.Range{Pre: "nope", Post: "1m"},
	})
	if code != 1 {
		t.Fatalf("runTicker() = %d, want 1 for an invalid range", code)
	}
}
