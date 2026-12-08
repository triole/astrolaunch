package conf

import (
	"astrolaunch/src/logger"
	"time"
)

type Conf struct {
	Now       Now
	FileName  string
	OpsFilter string
	Content   ConfContent
	Lg        *logger.Logger
	DryRun    bool
}

type Now struct {
	UTC   time.Time
	Local time.Time
}

type ConfContent struct {
	OpsDir       string   `yaml:"operations_dir"`
	Location     Location `yaml:"location"`
	DefaultRange Range    `yaml:"default_range"`
	OpsList      []string
	Operations   []Operation
}
type Operation struct {
	Name   string `yaml:"name"`
	At     string `yaml:"at"`
	AtTime time.Time
	// Events holds additional selectors for operations created from the exec
	// command. Config operations use At instead.
	Events []string   `yaml:"-"`
	Range  Range      `yaml:"range"`
	Exec   [][]string `yaml:"exec"`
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
	Pre  string `yaml:"pre"`
	Post string `yaml:"post"`
}

type Location struct {
	Lat float64
	Lon float64
}
