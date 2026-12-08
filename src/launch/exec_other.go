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

// killProcessGroup terminates the command. Processes it started are not tracked
// on this platform and may outlive it.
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
