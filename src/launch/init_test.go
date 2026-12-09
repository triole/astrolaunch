package launch

import (
	"astrolaunch/src/calc"
	"testing"
	"time"
)

// testLaunch returns a quiet Launch carrying the production defaults but no
// astro data, so tests never refresh a fixture Calc.
func testLaunch(t *testing.T) Launch {
	t.Helper()
	return Launch{Lg: testLogger(t), Timeout: DefaultExecTimeout, MaxWait: defaultMaxWait}
}

func TestRefreshCalcAtReinitializesWhenReady(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	initial := calc.Init(now.Add(-24*time.Hour), 51.5, -0.1)
	la := Launch{Calc: initial, CalcReady: true}

	la.refreshCalcAt(now)

	if !la.Calc.Time.Time.Equal(now.UTC()) {
		t.Fatalf("Calc time = %s, want %s", la.Calc.Time.Time, now.UTC())
	}
	if la.Calc.Location.Lat != 51.5 || la.Calc.Location.Lon != -0.1 {
		t.Fatalf("location = %+v, want 51.5/-0.1", la.Calc.Location)
	}
	if !la.Conf.Now.UTC.Equal(now.UTC()) {
		t.Fatalf("Conf.Now.UTC = %s, want %s", la.Conf.Now.UTC, now.UTC())
	}
}

func TestRefreshCalcAtSkipsWhenNotReady(t *testing.T) {
	marker := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	la := Launch{Calc: calc.Calc{Sun: map[string]time.Time{"marker": marker}}}
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	la.refreshCalcAt(now)

	if _, ok := la.Calc.Sun["marker"]; !ok {
		t.Fatal("refreshCalcAt reinitialized a Launch without CalcReady")
	}
	if !la.Conf.Now.UTC.Equal(now.UTC()) {
		t.Fatalf("Conf.Now.UTC = %s, want %s", la.Conf.Now.UTC, now.UTC())
	}
}
