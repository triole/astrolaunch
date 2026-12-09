// Package graph renders astro event times as an ASCII timeline. Every event is
// drawn on a shared 00:00-24:00 axis, so a glance shows how the events of a
// calculation are distributed over the day.
package graph

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"astrolaunch/src/calc"
)

const (
	// DefaultWidth is the number of columns between 00:00 and 24:00.
	DefaultWidth = 60
	// tickCount is the number of axis intervals, one label every six hours.
	tickCount = 4
	// marker is the glyph placed at an event time.
	marker = '*'
	// guide marks the intermediate axis ticks inside event rows.
	guide = ':'
)

// Event is one selector and the time it resolves to.
type Event struct {
	Selector string
	At       time.Time
}

// Render draws a diagram for one calculation. Events inside the displayed day
// window are sorted by time and get a row; events outside it, including next
// occurrences from a later date, are listed in the "events not in graph"
// table. Events without a time for the date are listed as unavailable instead
// of being silently dropped: pass the selectors the calculation was asked for,
// or nil to report against the full event catalog.
func Render(c calc.Calc, requested []string) string {
	return render(c, requested, 0)
}

// RenderWidth draws a diagram with an explicit plot width in columns. Widths
// below minPlotWidth are clamped, so the axis labels always fit.
func RenderWidth(c calc.Calc, requested []string, width int) string {
	return render(c, requested, width)
}

func render(c calc.Calc, requested []string, width int) string {
	start, end, zone := dayWindow(c)
	events := eventsOf(c, start, end)
	if at, ok := calculationTimeMarker(c, start, end); ok {
		events = append(events, Event{Selector: "CALC", At: at})
	}
	if width <= 0 {
		width = plotWidthFor(terminalWidth(), events)
	}
	if width < minPlotWidth {
		width = minPlotWidth
	}
	unavailable := unavailableEvents(c, requested)

	var b strings.Builder
	fmt.Fprintf(&b, "astro event times %s\n", c.DayLabel())
	writeNextTable(&b, nextEvents(c, start, end), zone)
	if len(events) == 0 {
		b.WriteString("no daily events for this date\n")
	} else {
		// Every plotted event is inside the same day window, so ordering by
		// the absolute instant also orders it by its place on the axis.
		sort.SliceStable(events, func(i, j int) bool {
			if events[i].At.Equal(events[j].At) {
				return events[i].Selector < events[j].Selector
			}
			return events[i].At.Before(events[j].At)
		})

		nameWidth := 0
		for _, ev := range events {
			if len(ev.Selector) > nameWidth {
				nameWidth = len(ev.Selector)
			}
		}
		// name, two spaces, HH:MM, two spaces, then the plot.
		gutter := nameWidth + 2 + len("15:04") + 2

		for _, ev := range events {
			row := plotRow(ev.At, start, end, eventGlyph(ev), width)
			fmt.Fprintf(
				&b, "%-*s  %s  %s\n",
				nameWidth, ev.Selector, ev.At.In(zone).Format("15:04"), row,
			)
		}

		b.WriteString(strings.Repeat(" ", gutter))
		b.WriteString(axisLine(width))
		b.WriteString("\n")
		b.WriteString(strings.Repeat(" ", gutter))
		b.WriteString(axisLabels(width))
		b.WriteString("\n")
	}
	if len(unavailable) > 0 {
		writeUnavailable(&b, unavailable)
	}
	return b.String()
}

// dayWindow returns the local calendar day the diagram covers and the zone its
// clock labels use. A calculation from Init covers the day it was calculated
// for; a Calc built by hand falls back to its timestamp. Events outside this
// window are reported separately, so a time on the previous or next date can
// never be plotted on the wrong side of the axis.
func dayWindow(c calc.Calc) (start, end time.Time, zone *time.Location) {
	anchor := c.Time.Time
	zone = anchor.Location()
	if dayStart, _ := c.DayWindow(); !dayStart.IsZero() {
		anchor = dayStart
		// Init converts event times to time.Local, so the diagram uses that
		// zone for both its labels and its day boundaries.
		zone = time.Local
	}
	year, month, day := anchor.Date()
	start = time.Date(year, month, day, 0, 0, 0, 0, zone)
	end = time.Date(year, month, day+1, 0, 0, 0, 0, zone)
	return start, end, zone
}

// writeUnavailable lists events without a time, wrapping long catalog lists so
// the report stays readable in a terminal.
func writeUnavailable(b *strings.Builder, unavailable []string) {
	const maxLine = 78
	prefix := "unavailable on this date: "
	line := prefix
	for i, selector := range unavailable {
		sep := ""
		if i > 0 {
			sep = ", "
		}
		if len(line)+len(sep)+len(selector) > maxLine && line != prefix {
			b.WriteString(line)
			b.WriteString("\n")
			line = strings.Repeat(" ", len(prefix))
			sep = ""
		}
		line += sep + selector
	}
	b.WriteString(line)
	b.WriteString("\n")
}

// dailyMoonEvent reports whether a moon event is expected on an ordinary date.
// Phases, apsides, eclipses and libration maxima are sparse by nature.
func dailyMoonEvent(event string) bool {
	switch event {
	case "rise", "set", "transit", "nadir":
		return true
	default:
		return false
	}
}

// eventsOf collects the events that occur inside the displayed day window.
// The window, not the calculation's daily bookkeeping, decides what is on the
// axis, so an event that falls on the previous or next local date is not drawn
// on the wrong side of the diagram.
func eventsOf(c calc.Calc, start, end time.Time) []Event {
	events := make([]Event, 0, len(c.Sun)+len(c.Moon)+len(c.Season))
	addEvent := func(selector string, at time.Time) {
		if at.IsZero() || at.Before(start) || !at.Before(end) {
			return
		}
		events = append(events, Event{Selector: selector, At: at})
	}
	for key, at := range c.Sun {
		addEvent("sun."+key, at)
	}
	for key, at := range c.Moon {
		addEvent("moon."+key, at)
	}
	for key, at := range c.Season {
		addEvent("season."+key, at)
	}
	return events
}

// nextEvents collects events outside the displayed day window, so the diagram
// can name their occurrence instead of dropping them.
func nextEvents(c calc.Calc, start, end time.Time) []Event {
	events := make([]Event, 0, len(c.Sun)+len(c.Moon)+len(c.Season))
	addEvent := func(selector string, at time.Time) {
		if at.IsZero() || (!at.Before(start) && at.Before(end)) {
			return
		}
		events = append(events, Event{Selector: selector, At: at})
	}
	for key, at := range c.Sun {
		addEvent("sun."+key, at)
	}
	for key, at := range c.Moon {
		addEvent("moon."+key, at)
	}
	for key, at := range c.Season {
		addEvent("season."+key, at)
	}
	return events
}

// minPlotWidth keeps the five six-hour axis labels from colliding.
const minPlotWidth = 32

// plotWidthFor fits the plot into the terminal, leaving room for the event
// label and time columns and the closing border.
func plotWidthFor(columns int, events []Event) int {
	if columns <= 0 {
		return DefaultWidth
	}
	nameWidth := 0
	for _, ev := range events {
		if len(ev.Selector) > nameWidth {
			nameWidth = len(ev.Selector)
		}
	}
	gutter := nameWidth + 2 + len("15:04") + 2
	width := columns - gutter - 1
	if width < minPlotWidth {
		width = minPlotWidth
	}
	return width
}

// calculationTimeMarker returns the calculation timestamp when it falls inside
// the displayed day. A Calc built by hand has no day window and gets no marker.
func calculationTimeMarker(c calc.Calc, start, end time.Time) (time.Time, bool) {
	if dayStart, _ := c.DayWindow(); dayStart.IsZero() {
		return time.Time{}, false
	}
	now := c.Time.Time
	if now.IsZero() || now.Before(start) || !now.Before(end) {
		return time.Time{}, false
	}
	return now, true
}

// eventGlyph distinguishes the calculation-time marker from event markers.
func eventGlyph(ev Event) rune {
	if ev.Selector == "CALC" {
		return '@'
	}
	return marker
}

// writeNextTable prints the events that are not drawn on the day axis, sorted
// by occurrence, above the diagram.
func writeNextTable(b *strings.Builder, events []Event, zone *time.Location) {
	if len(events) == 0 {
		return
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].Selector < events[j].Selector
		}
		return events[i].At.Before(events[j].At)
	})

	b.WriteString("events not in graph:\n")
	width := len("EVENT")
	for _, ev := range events {
		if len(ev.Selector) > width {
			width = len(ev.Selector)
		}
	}
	fmt.Fprintf(b, "%-*s  %s\n", width, "EVENT", "TIME")
	for _, ev := range events {
		fmt.Fprintf(b, "%-*s  %s\n", width, ev.Selector, ev.At.In(zone).Format("2006-01-02 15:04:05"))
	}
	b.WriteString("\n")
}

// unavailableEvents returns the requested selectors that have no time in c.
// With no request, the full catalog is checked, so events that do not happen on
// the date (an astronomical night in summer, a sunrise in polar night) are
// still named in the diagram.
func unavailableEvents(c calc.Calc, requested []string) []string {
	candidates := requested
	if len(candidates) == 0 {
		candidates = calc.EventSelectors()
	} else if expanded, err := calc.ExpandSelectors(candidates); err == nil {
		candidates = expanded
	}

	seen := make(map[string]struct{}, len(candidates))
	unavailable := make([]string, 0)
	for _, selector := range candidates {
		if _, ok := seen[selector]; ok {
			continue
		}
		seen[selector] = struct{}{}

		source, event, err := calc.ParseSelector(selector)
		if err != nil {
			continue
		}
		// Sparse lunar events are normally absent; only name them when the user
		// asked for them explicitly.
		if len(requested) == 0 && source == "moon" && !dailyMoonEvent(event) {
			continue
		}
		var at time.Time
		switch source {
		case "sun":
			at = c.Sun[event]
		case "moon":
			at = c.Moon[event]
		case "season":
			at = c.Season[event]
		}
		if at.IsZero() {
			unavailable = append(unavailable, selector)
		}
	}
	sort.Strings(unavailable)
	return unavailable
}

// plotRow returns one event row: a border, guides at the intermediate ticks,
// and the event marker at its position on the day.
func plotRow(at, start, end time.Time, glyph rune, width int) string {
	row := make([]rune, width+1)
	for i := range row {
		row[i] = ' '
	}
	for i := 1; i < tickCount; i++ {
		row[i*width/tickCount] = guide
	}
	row[0] = '|'
	row[width] = '|'
	row[column(at, start, end, width)] = glyph
	return string(row)
}

// column maps the instant at to a plot column within the day window. The full
// window span is used so a daylight-saving day stays proportionally correct.
func column(at, start, end time.Time, width int) int {
	span := end.Sub(start)
	if span <= 0 {
		return 0
	}
	seconds := at.Sub(start).Seconds()
	col := int(seconds / span.Seconds() * float64(width))
	if col < 0 {
		return 0
	}
	if col > width {
		return width
	}
	return col
}

// axisLine draws the borders and ticks that frame the plot.
func axisLine(width int) string {
	line := make([]rune, width+1)
	for i := range line {
		line[i] = ' '
	}
	for i := 0; i <= tickCount; i++ {
		line[i*width/tickCount] = '|'
	}
	return string(line)
}

// axisLabels renders the 00:00, 06:00, 12:00, 18:00 and 24:00 labels below the
// axis, centered on their ticks and kept inside the plot bounds.
func axisLabels(width int) string {
	line := make([]rune, width+1)
	for i := range line {
		line[i] = ' '
	}
	for i := 0; i <= tickCount; i++ {
		label := []rune(fmt.Sprintf("%02d:00", i*24/tickCount))
		pos := i*width/tickCount - len(label)/2
		if pos < 0 {
			pos = 0
		}
		if pos+len(label) > len(line) {
			pos = len(line) - len(label)
		}
		for j, r := range label {
			line[pos+j] = r
		}
	}
	return string(line)
}
