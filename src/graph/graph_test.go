package graph

import (
	"strings"
	"testing"
	"time"

	"astrolaunch/src/calc"
)

var testSelectors = []string{"moon.rise", "sun.dawn", "sun.solar_noon"}

func testCalc() calc.Calc {
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	var c calc.Calc
	c.Time.Time = date
	c.Sun = map[string]time.Time{
		"dawn":       time.Date(2024, 6, 1, 4, 3, 0, 0, time.UTC),
		"solar_noon": time.Date(2024, 6, 1, 13, 5, 0, 0, time.UTC),
	}
	c.Moon = map[string]time.Time{
		"rise": time.Date(2024, 6, 1, 0, 33, 0, 0, time.UTC),
	}
	return c
}

func TestRenderHeaderUsesCalculationDay(t *testing.T) {
	now := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	date := calc.LocalDate(now, 139.6503)
	c := calc.InitAt(now, date, 35.6762, 139.6503)

	out := RenderWidth(c, nil, DefaultWidth)
	want := "astro event times " + date.Format("2006-01-02") + "\n"
	if !strings.HasPrefix(out, want) {
		t.Fatalf("header = %q, want prefix %q", out, want)
	}
}

func TestRenderMarksEveryEvent(t *testing.T) {
	out := RenderWidth(testCalc(), testSelectors, DefaultWidth)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

	if !strings.HasPrefix(lines[0], "astro event times 2024-06-01") {
		t.Fatalf("header = %q", lines[0])
	}
	if len(lines) != 3+2+1 { // header, 3 events, axis, labels
		t.Fatalf("got %d lines, want 6:\n%s", len(lines), out)
	}

	const gutter = 14 + 2 + 5 + 2 // longest selector, time column, spacing
	want := []struct {
		selector string
		clock    string
		column   int
	}{
		{selector: "moon.rise", clock: "00:33", column: 1},
		{selector: "sun.dawn", clock: "04:03", column: 10},
		{selector: "sun.solar_noon", clock: "13:05", column: 32},
	}
	for i, tc := range want {
		line := lines[i+1]
		if !strings.HasPrefix(line, tc.selector) {
			t.Fatalf("row %d = %q, want selector %q", i, line, tc.selector)
		}
		if !strings.Contains(line, tc.clock) {
			t.Fatalf("row %d = %q, want time %q", i, line, tc.clock)
		}
		plot := []rune(line[gutter:])
		if len(plot) != DefaultWidth+1 {
			t.Fatalf("row %d plot width = %d, want %d", i, len(plot), DefaultWidth+1)
		}
		if plot[tc.column] != marker {
			t.Fatalf(
				"row %d marker at %d, want %d:\n%s", i, indexOf(plot, marker), tc.column, line,
			)
		}
		if strings.Count(string(plot), string(marker)) != 1 {
			t.Fatalf("row %d has more than one marker: %q", i, string(plot))
		}
	}
}

func TestRenderAxis(t *testing.T) {
	out := RenderWidth(testCalc(), testSelectors, DefaultWidth)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	axis := lines[len(lines)-2]
	labels := lines[len(lines)-1]

	const gutter = 14 + 2 + 5 + 2
	axisPlot := []rune(axis[gutter:])
	for _, tick := range []int{0, 15, 30, 45, 60} {
		if axisPlot[tick] != '|' {
			t.Fatalf("axis tick at %d = %q, want '|': %q", tick, axisPlot[tick], axis)
		}
	}

	for _, label := range []string{"00:00", "06:00", "12:00", "18:00", "24:00"} {
		if !strings.Contains(labels, label) {
			t.Fatalf("axis labels %q missing %q", labels, label)
		}
	}
}

func TestRenderEmptyCalculation(t *testing.T) {
	var c calc.Calc
	c.Time.Time = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	out := RenderWidth(c, nil, DefaultWidth)
	if !strings.Contains(out, "astro event times 2024-06-01") {
		t.Fatalf("empty graph header missing:\n%s", out)
	}
	if !strings.Contains(out, "no daily events for this date") {
		t.Fatalf("empty graph notice missing:\n%s", out)
	}
	if strings.Contains(out, string(marker)) {
		t.Fatalf("empty graph contains a marker:\n%s", out)
	}
}

func TestColumnClampsToDay(t *testing.T) {
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	tests := []struct {
		name string
		at   time.Time
		want int
	}{
		{name: "midnight", at: start, want: 0},
		{name: "noon", at: time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC), want: 30},
		{name: "last minute", at: time.Date(2024, 6, 1, 23, 59, 0, 0, time.UTC), want: 59},
		{name: "odd hour", at: time.Date(2024, 6, 1, 6, 0, 0, 0, time.UTC), want: 15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := column(tc.at, start, end, DefaultWidth); got != tc.want {
				t.Fatalf("column(%s) = %d, want %d", tc.at, got, tc.want)
			}
		})
	}
}

func indexOf(runes []rune, want rune) int {
	for i, r := range runes {
		if r == want {
			return i
		}
	}
	return -1
}

func TestRenderExcludesEventsOutsideDayWindow(t *testing.T) {
	var c calc.Calc
	c.Time.Time = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c.Sun = map[string]time.Time{
		"nadir": time.Date(2024, 5, 31, 23, 5, 0, 0, time.UTC),
		"dawn":  time.Date(2024, 6, 1, 0, 49, 0, 0, time.UTC),
	}

	out := RenderWidth(c, []string{"sun.dawn", "sun.nadir"}, DefaultWidth)
	if !strings.Contains(out, "astro event times 2024-06-01") {
		t.Fatalf("header is not the displayed day:\n%s", out)
	}
	if !strings.Contains(out, "sun.nadir  2024-05-31 23:05:00") {
		t.Fatalf("event from the previous day is not listed separately:\n%s", out)
	}
	if strings.Contains(out, "sun.nadir  23:05  |") {
		t.Fatalf("event from the previous day is plotted on the axis:\n%s", out)
	}
	if !strings.Contains(out, "sun.dawn  00:49  |") {
		t.Fatalf("event inside the day is not plotted:\n%s", out)
	}
}

func TestRenderPlotsSeasonOnDay(t *testing.T) {
	var c calc.Calc
	c.Time.Time = time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC)
	c.Season = map[string]time.Time{
		"summer_solstice": time.Date(2024, 6, 20, 20, 52, 0, 0, time.UTC),
	}

	out := RenderWidth(c, nil, DefaultWidth)
	if !strings.Contains(out, "season.summer_solstice  20:52  |") {
		t.Fatalf("season event on the day is not plotted:\n%s", out)
	}
	if strings.Contains(out, "events not in graph:") {
		t.Fatalf("season event on the day is reported as out of graph:\n%s", out)
	}
}

func TestRenderReportsUnavailableEvents(t *testing.T) {
	c := testCalc()

	all := Render(c, testSelectors)
	if strings.Contains(all, "unavailable on this date") {
		t.Fatalf("available events were reported as unavailable:\n%s", all)
	}

	selected := RenderWidth(c, []string{"sun.dawn", "sun.night"}, DefaultWidth)
	want := "unavailable on this date: sun.night\n"
	if !strings.Contains(selected, want) {
		t.Fatalf("selected unavailable event missing from %q:\n%s", want, selected)
	}
	if strings.Contains(selected, "sun.night_end") {
		t.Fatalf("graph reports events that were not requested:\n%s", selected)
	}

	catalog := RenderWidth(c, nil, DefaultWidth)
	for _, want := range []string{"sun.night", "sun.night_end", "moon.set"} {
		if !strings.Contains(catalog, want) {
			t.Fatalf("catalog check missing %q:\n%s", want, catalog)
		}
	}
}

func TestRenderShowsNextSeason(t *testing.T) {
	c := testCalc()
	c.Season = map[string]time.Time{
		"cross_quarter_summer": time.Date(2024, 8, 7, 0, 8, 0, 0, time.UTC),
		"equinox":              time.Date(2024, 9, 22, 12, 44, 0, 0, time.UTC),
		"winter_solstice":      time.Date(2024, 12, 21, 9, 21, 0, 0, time.UTC),
		"summer_solstice":      time.Date(2025, 6, 21, 2, 42, 0, 0, time.UTC),
	}

	out := RenderWidth(c, nil, DefaultWidth)
	previous := -1
	for _, want := range []struct {
		key  string
		when string
	}{
		{key: "cross_quarter_summer", when: "2024-08-07 00:08"},
		{key: "equinox", when: "2024-09-22 12:44"},
		{key: "winter_solstice", when: "2024-12-21 09:21"},
		{key: "summer_solstice", when: "2025-06-21 02:42"},
	} {
		selector := "season." + want.key
		index := strings.Index(out, selector)
		if index < 0 {
			t.Fatalf("graph missing %q:\n%s", selector, out)
		}
		if index < previous {
			t.Fatalf("season events are not chronological:\n%s", out)
		}
		previous = index
		lineEnd := strings.Index(out[index:], "\n")
		if lineEnd < 0 {
			lineEnd = len(out) - index
		}
		if !strings.Contains(out[index:index+lineEnd], want.when) {
			t.Fatalf("season %q is missing %q:\n%s", selector, want.when, out)
		}
	}
}

func TestRenderMarksCalculationTime(t *testing.T) {
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	c := calc.Init(now, 52.52, 13.4)

	out := RenderWidth(c, nil, DefaultWidth)
	if !strings.Contains(out, "CALC") {
		t.Fatalf("graph does not mark the calculation time:\n%s", out)
	}
	if !strings.Contains(out, "@") {
		t.Fatalf("graph current-time marker glyph missing:\n%s", out)
	}
}

func TestRenderOmitsCalculationTimeOutsideDay(t *testing.T) {
	now := time.Date(2024, 6, 2, 1, 0, 0, 0, time.UTC)
	date := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	c := calc.InitAt(now, date, 52.52, 13.4)

	if strings.Contains(RenderWidth(c, nil, DefaultWidth), "CALC") {
		t.Fatalf("graph marks a calculation time outside the displayed day:\n%s", RenderWidth(c, nil, DefaultWidth))
	}
}

func TestRenderWidthClampsToMinimum(t *testing.T) {
	want := RenderWidth(testCalc(), testSelectors, minPlotWidth)
	for _, width := range []int{1, 2, 3, 4, minPlotWidth - 1} {
		if got := RenderWidth(testCalc(), testSelectors, width); got != want {
			t.Fatalf("RenderWidth(..., %d) differs from the minimum-width output", width)
		}
	}
}

func TestRenderWidth(t *testing.T) {
	const width = 100
	out := RenderWidth(testCalc(), testSelectors, width)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	axis := lines[len(lines)-2]

	const gutter = 14 + 2 + 5 + 2
	plot := []rune(axis[gutter:])
	if len(plot) != width+1 {
		t.Fatalf("plot width = %d, want %d", len(plot), width+1)
	}
	for _, tick := range []int{0, 25, 50, 75, 100} {
		if plot[tick] != '|' {
			t.Fatalf("tick at %d = %q, want '|'", tick, plot[tick])
		}
	}
}

func TestPlotWidthFor(t *testing.T) {
	events := []Event{{Selector: "sun.rise"}}
	tests := []struct {
		columns int
		want    int
	}{
		{columns: 0, want: DefaultWidth},
		{columns: 100, want: 100 - (8 + 2 + 5 + 2) - 1},
		{columns: 40, want: minPlotWidth},
	}
	for _, tc := range tests {
		if got := plotWidthFor(tc.columns, events); got != tc.want {
			t.Fatalf("plotWidthFor(%d) = %d, want %d", tc.columns, got, tc.want)
		}
	}
}

func TestRenderAutoWidth(t *testing.T) {
	t.Setenv("COLUMNS", "120")
	out := Render(testCalc(), testSelectors)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	axis := lines[len(lines)-2]

	const gutter = 14 + 2 + 5 + 2
	plot := []rune(axis[gutter:])
	// 120 columns, 23 for label/time, one closing border.
	if len(plot) != 120-gutter {
		t.Fatalf("auto plot width = %d, want %d", len(plot), 120-gutter)
	}
}
