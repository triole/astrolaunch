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
	// plotWidth is the number of columns between 00:00 and 24:00. With five
	// axis labels it keeps the chart readable in a default terminal.
	plotWidth = 60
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

// Render draws a diagram for one calculation. Events are sorted by time and
// every available event of the calculation gets its own row. Events without a
// time for the date are listed as unavailable instead of being silently
// dropped: pass the selectors the calculation was asked for, or nil to report
// against the full event catalog.
func Render(c calc.Calc, requested []string) string {
	events := eventsOf(c)
	unavailable := unavailableEvents(c, requested)

	var b strings.Builder
	fmt.Fprintf(&b, "astro event times %s\n", dayOf(c, events).Format("2006-01-02"))
	if len(events) == 0 {
		b.WriteString("no daily events for this date\n")
	} else {
		sort.SliceStable(events, func(i, j int) bool {
			left, right := clockSeconds(events[i].At), clockSeconds(events[j].At)
			if left == right {
				if events[i].At.Equal(events[j].At) {
					return events[i].Selector < events[j].Selector
				}
				return events[i].At.Before(events[j].At)
			}
			return left < right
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
			row := plotRow(ev.At)
			fmt.Fprintf(
				&b, "%-*s  %s  %s\n",
				nameWidth, ev.Selector, ev.At.Format("15:04"), row,
			)
		}

		b.WriteString(strings.Repeat(" ", gutter))
		b.WriteString(axisLine())
		b.WriteString("\n")
		b.WriteString(strings.Repeat(" ", gutter))
		b.WriteString(axisLabels())
		b.WriteString("\n")
	}
	if len(unavailable) > 0 {
		writeUnavailable(&b, unavailable)
	}
	writeNext(&b, c)
	return b.String()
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

// eventsOf collects the sun and moon events that occur on the calculation's
// day.
func eventsOf(c calc.Calc) []Event {
	events := make([]Event, 0, len(c.Sun)+len(c.Moon))
	addEvent := func(selector string, at time.Time) {
		if at.IsZero() || !c.IsDaily(selector) {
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
	return events
}

// nextEvents collects sun and moon events that do not occur on the calculation
// day, so the diagram can name their next occurrence.
func nextEvents(c calc.Calc) []Event {
	events := make([]Event, 0, len(c.Sun)+len(c.Moon))
	addEvent := func(selector string, at time.Time) {
		if at.IsZero() || c.IsDaily(selector) {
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
		if !at.IsZero() {
			events = append(events, Event{Selector: "season." + key, At: at})
		}
	}
	return events
}

// writeNext lists events outside the day, sorted by occurrence.
func writeNext(b *strings.Builder, c calc.Calc) {
	events := nextEvents(c)
	if len(events) == 0 {
		return
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].Selector < events[j].Selector
		}
		return events[i].At.Before(events[j].At)
	})
	width := 0
	for _, ev := range events {
		if len(ev.Selector) > width {
			width = len(ev.Selector)
		}
	}
	for _, ev := range events {
		fmt.Fprintf(b, "next %-*s  %s\n", width, ev.Selector, ev.At.Format("2006-01-02 15:04"))
	}
}

// unavailableEvents returns the requested selectors that have no time in c.
// With no request, the full catalog is checked, so events that do not happen on
// the date (an astronomical night in summer, a sunrise in polar night) are
// still named in the diagram.
func unavailableEvents(c calc.Calc, requested []string) []string {
	candidates := requested
	if len(candidates) == 0 {
		candidates = calc.EventSelectors()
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

// dayOf returns the calendar date the diagram describes. Solar noon is the
// most reliable anchor when it is available; otherwise the earliest event or
// the calculation timestamp is used.
func dayOf(c calc.Calc, events []Event) time.Time {
	if noon, ok := c.Sun["solar_noon"]; ok && !noon.IsZero() {
		return noon
	}
	var earliest time.Time
	for _, ev := range events {
		if earliest.IsZero() || ev.At.Before(earliest) {
			earliest = ev.At
		}
	}
	if !earliest.IsZero() {
		return earliest
	}
	return c.Time.Time
}

// plotRow returns one event row: a border, guides at the intermediate ticks,
// and the event marker at its position on the day.
func plotRow(at time.Time) string {
	row := make([]rune, plotWidth+1)
	for i := range row {
		row[i] = ' '
	}
	for i := 1; i < tickCount; i++ {
		row[i*plotWidth/tickCount] = guide
	}
	row[0] = '|'
	row[plotWidth] = '|'
	row[column(at)] = marker
	return string(row)
}

// clockSeconds returns the second of the day a time is drawn at.
func clockSeconds(at time.Time) int {
	return at.Hour()*3600 + at.Minute()*60 + at.Second()
}

// column maps the clock time of at to a plot column. Seconds are included so
// events a few minutes apart stay individually visible where width permits.
func column(at time.Time) int {
	seconds := clockSeconds(at)
	col := seconds * plotWidth / (24 * 60 * 60)
	if col < 0 {
		return 0
	}
	if col > plotWidth {
		return plotWidth
	}
	return col
}

// axisLine draws the borders and ticks that frame the plot.
func axisLine() string {
	line := make([]rune, plotWidth+1)
	for i := range line {
		line[i] = ' '
	}
	for i := 0; i <= tickCount; i++ {
		line[i*plotWidth/tickCount] = '|'
	}
	return string(line)
}

// axisLabels renders the 00:00, 06:00, 12:00, 18:00 and 24:00 labels below the
// axis, centered on their ticks and kept inside the plot bounds.
func axisLabels() string {
	line := make([]rune, plotWidth+1)
	for i := range line {
		line[i] = ' '
	}
	for i := 0; i <= tickCount; i++ {
		label := []rune(fmt.Sprintf("%02d:00", i*24/tickCount))
		pos := i*plotWidth/tickCount - len(label)/2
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
