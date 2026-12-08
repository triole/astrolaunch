//go:build !unix

package main

import "os"

// interruptSignals are the signals that stop a running command. This platform
// has no SIGTERM, so only an interrupt is handled.
func interruptSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}
