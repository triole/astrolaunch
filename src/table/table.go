// Package table renders the events of a calculation as a time-ordered table.
package table

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"astrolaunch/src/calc"
)

// event is one selector and the time it resolves to.
type event struct {
	selector string
	at       time.Time
}

// Render returns one calculation as a table sorted by occurrence. Sun, moon and
// season events share one table, so upcoming season instants follow the daily
// events. The calculation timestamp supplies the header date.
func Render(c calc.Calc) string {
	events := collect(c)

	var b strings.Builder
	fmt.Fprintf(&b, "astro event times %s\n", c.Time.Time.Format("2006-01-02"))
	if len(events) == 0 {
		b.WriteString("no events for this date\n")
		return b.String()
	}

	sort.SliceStable(events, func(i, j int) bool {
		if events[i].at.Equal(events[j].at) {
			return events[i].selector < events[j].selector
		}
		return events[i].at.Before(events[j].at)
	})

	width := len("EVENT")
	for _, ev := range events {
		if len(ev.selector) > width {
			width = len(ev.selector)
		}
	}
	fmt.Fprintf(&b, "%-*s  %s\n", width, "EVENT", "TIME")
	for _, ev := range events {
		fmt.Fprintf(&b, "%-*s  %s\n", width, ev.selector, ev.at.Format("2006-01-02 15:04:05"))
	}
	return b.String()
}

// collect returns every available event of a calculation.
func collect(c calc.Calc) []event {
	events := make([]event, 0, len(c.Sun)+len(c.Moon)+len(c.Season))
	for key, at := range c.Sun {
		if !at.IsZero() {
			events = append(events, event{selector: "sun." + key, at: at})
		}
	}
	for key, at := range c.Moon {
		if !at.IsZero() {
			events = append(events, event{selector: "moon." + key, at: at})
		}
	}
	for key, at := range c.Season {
		if !at.IsZero() {
			events = append(events, event{selector: "season." + key, at: at})
		}
	}
	return events
}
