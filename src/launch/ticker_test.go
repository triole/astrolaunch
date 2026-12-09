package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/logger"
	"context"
	"strings"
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

	_, code := la.runTicker(conf.Operation{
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

	_, code := la.runTicker(conf.Operation{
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
	if la.Timeout != DefaultExecTimeout {
		t.Fatalf("Timeout = %s, want %s", la.Timeout, DefaultExecTimeout)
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
	_, code := la.runTicker(conf.Operation{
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

	_, code := la.runTicker(conf.Operation{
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

	_, code := la.runTicker(conf.Operation{
		Name:   "invalid range",
		Events: []string{"sun.dawn"},
		Range:  conf.Range{Pre: "nope", Post: "1m"},
	})
	if code != 1 {
		t.Fatalf("runTicker() = %d, want 1 for an invalid range", code)
	}
}

func TestRunTickerStopsWhenInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := Launch{
		Calc:              calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(time.Hour)}},
		Lg:                testLogger(t),
		MaxWait:           time.Hour, // must not be reached
		Ctx:               ctx,
		InterruptExitCode: func() int { return 143 },
	}
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, code := la.runTicker(conf.Operation{
		Name:   "wait",
		Events: []string{"sun.rise"},
		Range:  conf.Range{Pre: "1m", Post: "1m"},
	})
	if code != 143 {
		t.Fatalf("runTicker() = %d, want the configured interrupt status 143", code)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("runTicker() returned after %s, want it to stop promptly", elapsed)
	}
}

func TestRunStopsWhenInterrupted(t *testing.T) {
	var buf strings.Builder
	lg, err := logger.NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // interrupted before the run starts

	la := Launch{
		Conf: conf.Conf{Content: conf.ConfContent{
			Operations: []conf.Operation{{
				Name:   "op",
				Events: []string{"sun.rise"},
				Range:  conf.Range{Pre: "1m", Post: "1m"},
				Exec:   [][]string{{"echo", "should not run"}},
			}},
		}},
		Calc:              calc.Calc{Sun: map[string]time.Time{"rise": time.Now()}},
		Lg:                lg,
		Ctx:               ctx,
		InterruptExitCode: func() int { return 130 },
	}

	if code := la.Run(); code != 130 {
		t.Fatalf("Run() = %d, want the configured interrupt status 130", code)
	}
	log := buf.String()
	if strings.Contains(log, "exec operation") {
		t.Fatalf("Run executed an operation after cancellation:\n%s", log)
	}
	if !strings.Contains(log, "run interrupted") {
		t.Fatalf("Run did not report the interruption:\n%s", log)
	}
}

func TestRunTickerFiresOnZeroWidthWindow(t *testing.T) {
	// A window of exactly one instant must still fire: the waiter sleeps until
	// the window opens instead of sampling once a second.
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(300 * time.Millisecond)}},
		Lg:      testLogger(t),
		MaxWait: 5 * time.Second,
	}

	outcome, code := la.runTicker(conf.Operation{
		Name:   "instant",
		Events: []string{"sun.rise"},
		Range:  conf.Range{Pre: "0s", Post: "0s"},
	})
	if code != 0 {
		t.Fatalf("runTicker() code = %d, want 0", code)
	}
	if !outcome.Matched {
		t.Fatal("runTicker() did not report the window as reached")
	}
}

func TestRunTickerFiresOnNarrowWindow(t *testing.T) {
	la := Launch{
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(300 * time.Millisecond)}},
		Lg:      testLogger(t),
		MaxWait: 5 * time.Second,
	}

	outcome, code := la.runTicker(conf.Operation{
		Name:   "narrow",
		Events: []string{"sun.rise"},
		Range:  conf.Range{Pre: "0s", Post: "10ms"},
	})
	if code != 0 || !outcome.Matched {
		t.Fatalf("runTicker() = %v/%d, want a match", outcome, code)
	}
}

func TestWaitAndRunRunsAfterWaiting(t *testing.T) {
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
					Name:   "instant",
					Events: []string{"sun.rise"},
					Range:  conf.Range{Pre: "0s", Post: "0s"},
					Exec:   [][]string{{"echo", "done"}},
				}},
			},
		},
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(200 * time.Millisecond)}},
		Lg:      lg,
		MaxWait: 5 * time.Second,
	}

	if code := la.WaitAndRun(); code != 0 {
		t.Fatalf("WaitAndRun() = %d, want 0", code)
	}
	log := buf.String()
	if !strings.Contains(log, "exec operation") {
		t.Fatalf("operation was not executed after waiting:\n%s", log)
	}
	if strings.Contains(log, "skip operation") {
		t.Fatalf("operation was skipped after waiting:\n%s", log)
	}
}

func TestWaitAndRunRunsEveryOperationAfterWaiting(t *testing.T) {
	var buf strings.Builder
	lg, err := logger.NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	op := conf.Operation{
		Events: []string{"sun.rise"},
		Range:  conf.Range{Pre: "0s", Post: "0s"},
		Exec:   [][]string{{"echo", "done"}},
	}
	second := op
	second.Name = "second"
	op.Name = "first"

	la := Launch{
		Conf: conf.Conf{
			DryRun:  true,
			Content: conf.ConfContent{Operations: []conf.Operation{op, second}},
		},
		Calc:    calc.Calc{Sun: map[string]time.Time{"rise": time.Now().Add(200 * time.Millisecond)}},
		Lg:      lg,
		MaxWait: 5 * time.Second,
	}

	if code := la.WaitAndRun(); code != 0 {
		t.Fatalf("WaitAndRun() = %d, want 0", code)
	}
	if got := strings.Count(buf.String(), "exec operation"); got != 2 {
		t.Fatalf("executed %d operations, want 2:\n%s", got, buf.String())
	}
	if strings.Contains(buf.String(), "skip operation") {
		t.Fatalf("an operation was skipped after waiting:\n%s", buf.String())
	}
}
