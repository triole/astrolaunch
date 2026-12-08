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
	Name   string
	At     string
	AtTime time.Time
	// Events holds the selectors for an operation. Exec operations use several
	// events; At remains available for callers that construct a single-event
	// operation directly.
	Events []string
	Range  Range
	Exec   [][]string
}

// Selectors returns the astro events the operation triggers on.
func (op Operation) Selectors() []string {
	if len(op.Events) > 0 {
		return op.Events
	}
	if op.At == "" {
		return nil
	}
	return []string{op.At}
}

type Range struct {
	Pre  string
	Post string
}

type Location struct {
	Lat float64
	Lon float64
}
