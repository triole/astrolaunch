//go:build !unix

package main

import "os"

// interruptSignals are the signals that stop a running command. This platform
// has no SIGTERM, so only an interrupt is handled.
func interruptSignals() []interruptSignal {
	return []interruptSignal{{signal: os.Interrupt, code: 130}}
}
