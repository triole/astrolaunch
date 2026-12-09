//go:build !linux && !darwin && !freebsd

package graph

// terminalColumns has no portable implementation on this platform.
func terminalColumns() int { return 0 }
