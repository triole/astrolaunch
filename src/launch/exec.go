package launch

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

const defaultExecTimeout = 120 * time.Second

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
	var err error
	var exitcode int

	timeout := la.Timeout
	if timeout <= 0 {
		timeout = defaultExecTimeout
	}
	base := la.context()
	ctx, cancel := context.WithTimeout(base, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdArr[0], cmdArr[1:]...)
	// Run the command in its own process group, so that a timeout or an
	// interrupt can terminate the processes it starts, not just the command.
	configureProcess(cmd)
	cmd.Cancel = func() error { return killProcessGroup(cmd) }

	// Child output must not share a stream with the log records: raw lines
	// would break a JSON log. The logger picks a safe destination, which is a
	// real file: the child inherits the descriptor instead of a pipe, so a
	// descendant that outlives the command cannot hold the write end open and
	// stall the run or turn it into a failure.
	out := la.Lg.ChildOutput()
	cmd.Stdout = out
	cmd.Stderr = out

	if err = cmd.Run(); err != nil {
		exitcode = 1
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			err = fmt.Errorf("command timed out after %s: %w", timeout, err)
		case errors.Is(base.Err(), context.Canceled):
			err = fmt.Errorf("command interrupted: %w", err)
		}
		var exiterr *exec.ExitError
		if errors.As(err, &exiterr) {
			if code := exiterr.ExitCode(); code > 0 {
				exitcode = code
			}
		}
	}

	fields := map[string]any{"cmd": cmdArr, "error": err}
	if err != nil {
		la.Lg.Error("exec failed", fields)
	} else {
		la.Lg.Debug("exec successful", fields)
	}
	return exitcode, err
}
