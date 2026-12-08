//go:build !unix

package launch

import (
	"errors"
	"os"
	"os/exec"
)

// configureProcess is a no-op: this platform has no POSIX process groups, so
// only the command itself can be signalled.
func configureProcess(_ *exec.Cmd) {}

// signalProcessGroup terminates the command. This platform cannot forward a
// signal to a group, so the command is killed instead; processes it started are
// not tracked and may outlive it.
func signalProcessGroup(cmd *exec.Cmd, _ os.Signal) error {
	return killProcessGroup(cmd)
}

// sweepProcessGroup is a no-op: without POSIX process groups there is nothing
// beyond the command itself to sweep.
func sweepProcessGroup(_ int) error { return nil }

// killProcessGroup terminates the command.
func killProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return os.ErrProcessDone
	}
	if err := cmd.Process.Kill(); err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}
