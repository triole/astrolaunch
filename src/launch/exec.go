package launch

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// DefaultExecTimeout bounds each child command when no explicit timeout is
// configured. It is the single source of truth for the command-line default.
const DefaultExecTimeout = 5 * time.Minute

// ErrInterrupted marks a command that was stopped because the run was canceled.
var ErrInterrupted = errors.New("interrupted")

// interruptGrace is how long an interrupted command may take to shut down after
// the signal was forwarded to it before its process group is force-killed.
const interruptGrace = 2 * time.Second

// execute runs every command of an operation and reports the first failure and
// the first non-zero exit code.
func (la Launch) execute(cmds [][]string) (exitcode int, err error) {
	for _, cmdArr := range cmds {
		if la.Conf.DryRun {
			continue
		}
		code, cmdErr := la.runCmd(cmdArr)
		if cmdErr != nil && err == nil {
			err = cmdErr
		}
		if code != 0 && exitcode == 0 {
			exitcode = code
		}
	}
	return
}

func (la Launch) runCmd(cmdArr []string) (int, error) {
	var exitcode int

	timeout := la.Timeout
	if timeout <= 0 {
		timeout = DefaultExecTimeout
	}
	base := la.context()
	ctx, cancel := context.WithTimeout(base, timeout)
	defer cancel()

	// Closed once the command is done, so a pending escalation stops waiting.
	done := make(chan struct{})
	defer close(done)

	cmd := exec.CommandContext(ctx, cmdArr[0], cmdArr[1:]...)
	// Run the command in its own process group, so that a timeout or an
	// interrupt can terminate the processes it starts, not just the command.
	// A descendant that detaches into its own session leaves the group and is
	// not followed: without cgroups there is nothing left to signal.
	configureProcess(cmd)
	cmd.Cancel = func() error { return la.cancelCommand(ctx, cmd, done) }

	// Child output must not share a stream with the log records: raw lines
	// would break a JSON log. The logger picks safe destinations, which are real
	// files: the child inherits the descriptors instead of pipes, so a descendant
	// that outlives the command cannot hold a write end open and stall the run or
	// turn it into a failure. The child's stdout and stderr stay separate.
	stdout, stderr := la.Lg.ChildOutputs()
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	// Start and Wait are separate so a force kill only ever touches a started
	// command: cmd.Process is written by Start and read by the killer.
	err := cmd.Start()
	if err == nil {
		// A second interrupt force-kills the command instead of waiting out the
		// grace, so a command that ignores the signal cannot hold up the exit.
		if force := la.ForceKill; force != nil {
			go func() {
				select {
				case <-force:
					_ = killProcessGroup(cmd)
				case <-done:
				}
			}()
		}
		err = cmd.Wait()
	}

	// A run stopped by a signal reports the command's own status only when the
	// command handled the signal and exited with one; otherwise it reports the
	// conventional 128+signal status.
	interrupted := base.Err() != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded)
	if interrupted && cmd.Process != nil {
		// The command may have exited on the signal while descendants ignored it:
		// sweep what is left of its process group. A daemon that was launched by a
		// command that exited normally is not touched, because this only runs for
		// interrupted runs.
		_ = sweepProcessGroup(cmd.Process.Pid)
	}
	switch {
	case interrupted:
		exitcode = la.interruptExitCode()
		// exec reports context.Canceled when a command it interrupted exits
		// cleanly, so that case is a clean end, not a failure.
		if err == nil || errors.Is(err, context.Canceled) {
			err = ErrInterrupted
		} else {
			err = fmt.Errorf("%w: %w", ErrInterrupted, err)
		}
	case err != nil:
		exitcode = 1
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("command timed out after %s: %w", timeout, err)
		}
	}
	if err != nil {
		var exiterr *exec.ExitError
		if errors.As(err, &exiterr) {
			if code := exiterr.ExitCode(); code > 0 {
				exitcode = code
			}
		}
	}

	fields := map[string]any{"cmd": cmdArr, "error": err}
	switch {
	case interrupted:
		// The user stopped the run; that is not a command failure.
		la.Lg.Warn("exec interrupted", fields)
	case err != nil:
		la.Lg.Error("exec failed", fields)
	default:
		la.Lg.Debug("exec successful", fields)
	}
	return exitcode, err
}

// cancelCommand stops a command whose context is done. A timeout kills the
// process group at once: the deadline has passed. An interrupt forwards the
// signal that arrived, so the command can flush, close or save state, and
// force-kills the group if it is still running after interruptGrace.
func (la Launch) cancelCommand(ctx context.Context, cmd *exec.Cmd, done <-chan struct{}) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return killProcessGroup(cmd)
	}
	sig := la.interruptSignal()
	if sig == nil {
		return killProcessGroup(cmd)
	}
	if err := signalProcessGroup(cmd, sig); err != nil {
		return err
	}
	go func() {
		timer := time.NewTimer(interruptGrace)
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
			_ = killProcessGroup(cmd)
		}
	}()
	return nil
}
