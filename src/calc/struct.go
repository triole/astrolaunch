package calc

import "time"

type Calc struct {
	Time     tTime      `json:"time" toml:"time" yaml:"time"`
	Location tLocation  `json:"location" toml:"location" yaml:"location"`
	Sun      tSunLight  `json:"sun" toml:"sun" yaml:"sun"`
	Moon     tMoonLight `json:"moon" toml:"moon" yaml:"moon"`
	Season   tSeason    `json:"season" toml:"season" yaml:"season"`
	Day      tDay       `json:"day" toml:"day" yaml:"day"`

	// dayStart anchors the local day the daily events were calculated for.
	dayStart time.Time
	// daily records which selectors were produced for that day. Filled next
	// occurrences are not marked daily.
	daily map[string]struct{}
}

// IsDaily reports whether selector occurred on the calculated day. A Calc built
// by hand has no daily set and treats every present event as daily.
func (c Calc) IsDaily(selector string) bool {
	if c.daily == nil {
		return true
	}
	_, ok := c.daily[selector]
	return ok
}

// DayWindow returns the local day the calculation describes. It is zero for a
// Calc that was not produced by Init.
func (c Calc) DayWindow() (start, end time.Time) {
	if c.dayStart.IsZero() {
		return time.Time{}, time.Time{}
	}
	return c.dayStart, c.dayStart.Add(24 * time.Hour)
}

// DayLabel returns the calendar date of the day the calculation describes. A
// Calc built by hand falls back to its timestamp. It is the header shared by
// the table and graph renderers.
func (c Calc) DayLabel() string {
	start, _ := c.DayWindow()
	if start.IsZero() {
		start = c.Time.Time
	}
	return start.Format("2006-01-02")
}

type tTime struct {
	Time time.Time `json:"time" toml:"time" yaml:"time"`
	// TZ   string    `json:"tz" toml:"tz" yaml:"tz"`
}

type tLocation struct {
	Lat float64 `json:"lat" toml:"lat" yaml:"lat"`
	Lon float64 `json:"lon" toml:"lon" yaml:"lon"`
}

type tSunLight map[string]time.Time
type tMoonLight map[string]time.Time
type tSeason map[string]time.Time
type tDay struct {
	Length   time.Duration `json:"length" toml:"length" yaml:"length"`
	LengthHR string        `json:"length_hr" toml:"length_hr" yaml:"length_hr"`
}

func newDataset() (ds Calc) {
	ds.Sun = make(tSunLight)
	ds.Moon = make(tMoonLight)
	ds.Season = make(tSeason)
	return
}
