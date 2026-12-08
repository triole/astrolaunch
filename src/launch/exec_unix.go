//go:build unix

package launch

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// configureProcess starts the command in its own process group, so a signal can
// reach every process it starts and not just the command itself.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// signalProcessGroup forwards sig to the command's process group. It reports
// os.ErrProcessDone once the command is gone, which exec treats as "the command
// finished on its own" instead of as a cancellation failure.
func signalProcessGroup(cmd *exec.Cmd, sig os.Signal) error {
	s, ok := sig.(syscall.Signal)
	if !ok {
		return killProcessGroup(cmd)
	}
	proc, err := signalableProcess(cmd)
	if err != nil {
		return err
	}
	// configureProcess made the command a process group leader, so its group ID
	// is its PID. The negative PID addresses the whole group.
	if err := syscall.Kill(-proc.Pid, s); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}

// killProcessGroup force-kills the command's process group.
func killProcessGroup(cmd *exec.Cmd) error {
	proc, err := signalableProcess(cmd)
	if err != nil {
		return err
	}
	if err := syscall.Kill(-proc.Pid, syscall.SIGKILL); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}

// sweepProcessGroup kills whatever is left of a process group whose command was
// reaped. Descendants may outlive the command, so the group is probed first; the
// group ID belonged to the command until a moment ago.
func sweepProcessGroup(pid int) error {
	if pid <= 0 {
		return os.ErrProcessDone
	}
	if err := syscall.Kill(-pid, 0); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}

// signalableProcess returns the command's process if it is still ours to signal.
//
// exec may call Cancel while Wait is reaping the command; the stdlib expects
// that race and guards its own signals with the process state. A signal 0 probe
// goes through the same guard, so it tells us whether the PID - and with it the
// process group ID - is still ours to signal. Without it a raw kill(-pid) could
// reach a recycled group.
func signalableProcess(cmd *exec.Cmd) (*os.Process, error) {
	proc := cmd.Process
	if proc == nil {
		return nil, os.ErrProcessDone
	}
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return nil, os.ErrProcessDone
		}
		return nil, err
	}
	return proc, nil
}
