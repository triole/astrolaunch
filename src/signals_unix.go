//go:build unix

package main

import (
	"os"
	"syscall"
)

// interruptSignals are the signals that stop a running command and the
// processes it started, with the conventional exit code reported for each.
func interruptSignals() []interruptSignal {
	return []interruptSignal{
		{signal: os.Interrupt, code: 130},
		{signal: syscall.SIGTERM, code: 143},
	}
}
