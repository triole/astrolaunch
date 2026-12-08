//go:build unix

package main

import (
	"os"
	"syscall"
)

// interruptSignals are the signals that stop a running command and the
// processes it started.
func interruptSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM}
}
