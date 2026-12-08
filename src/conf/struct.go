package conf

import (
	"astrolaunch/src/logger"
	"time"
)

type Conf struct {
	Now     Now
	Content ConfContent
	Lg      *logger.Logger
	DryRun  bool
}

type Now struct {
	UTC   time.Time
	Local time.Time
}

type ConfContent struct {
	Location   Location
	Operations []Operation
}

type Operation struct {
	Name string
	// Events holds the astro event selectors the operation triggers on. Exec
	// operations carry several; the command runs once when any of them matches.
	Events []string
	Range  Range
	Exec   [][]string
}

type Range struct {
	Pre  string
	Post string
}

type Location struct {
	Lat float64
	Lon float64
}
