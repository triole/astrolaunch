package table

import (
	"strings"
	"testing"
	"time"

	"astrolaunch/src/calc"
)

func TestRenderSortsByTimeAndIncludesSeason(t *testing.T) {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	var c calc.Calc
	c.Time.Time = date
	c.Sun = map[string]time.Time{
		"dawn": time.Date(2024, 6, 1, 4, 3, 0, 0, time.UTC),
		"dusk": time.Date(2024, 6, 1, 22, 8, 0, 0, time.UTC),
	}
	c.Moon = map[string]time.Time{
		"rise": time.Date(2024, 6, 1, 0, 33, 0, 0, time.UTC),
	}
	c.Season = map[string]time.Time{
		"summer_solstice": time.Date(2024, 6, 20, 20, 52, 0, 0, time.UTC),
	}

	out := Render(c)
	if !strings.HasPrefix(out, "astro event times 2024-06-01\n") {
		t.Fatalf("header = %q", out)
	}
	if !strings.Contains(out, "EVENT") || !strings.Contains(out, "TIME") {
		t.Fatalf("table header missing:\n%s", out)
	}

	order := []string{"moon.rise", "sun.dawn", "sun.dusk", "season.summer_solstice"}
	previous := -1
	for _, selector := range order {
		index := strings.Index(out, selector)
		if index < 0 {
			t.Fatalf("table missing %q:\n%s", selector, out)
		}
		if index < previous {
			t.Fatalf("events are not sorted by occurrence:\n%s", out)
		}
		previous = index
	}
	for _, want := range []string{
		"2024-06-01 00:33:00",
		"2024-06-01 04:03:00",
		"2024-06-20 20:52:00",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("table missing timestamp %q:\n%s", want, out)
		}
	}
}

func TestRenderHeaderUsesCalculationDay(t *testing.T) {
	now := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	date := calc.LocalDate(now, 139.6503)
	c := calc.InitAt(now, date, 35.6762, 139.6503)

	out := Render(c)
	want := "astro event times " + date.Format("2006-01-02") + "\n"
	if !strings.HasPrefix(out, want) {
		t.Fatalf("header = %q, want prefix %q", out, want)
	}
	stale := "astro event times " + now.Format("2006-01-02")
	if strings.HasPrefix(out, stale) {
		t.Fatalf("header uses the calculation timestamp instead of the day anchor:\n%s", out)
	}
}

func TestRenderEmptyCalculation(t *testing.T) {
	var c calc.Calc
	c.Time.Time = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	out := Render(c)
	if !strings.Contains(out, "astro event times 2024-06-01") {
		t.Fatalf("empty table header missing:\n%s", out)
	}
	if !strings.Contains(out, "no events for this date") {
		t.Fatalf("empty table notice missing:\n%s", out)
	}
}
