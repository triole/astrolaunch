package launch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

const (
	defaultExecTimeout = 120 * time.Second
	maxCapturedOutput  = 1 << 20 // 1 MiB retained for diagnostics
	childWaitDelay     = 5 * time.Second
)

// cappedBuffer keeps a bounded amount of child output for log records while
// still reporting a full write to io.MultiWriter.
type cappedBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	written := len(p)
	remaining := b.limit - b.Buffer.Len()
	if remaining <= 0 {
		if len(p) > 0 {
			b.truncated = true
		}
		return written, nil
	}
	if len(p) > remaining {
		b.truncated = true
		p = p[:remaining]
	}
	_, _ = b.Buffer.Write(p)
	return written, nil
}

// Truncated reports whether any child output was dropped from the captured
// buffer because it exceeded the limit.
func (b *cappedBuffer) Truncated() bool {
	return b.truncated
}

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
	stdBuffer := cappedBuffer{limit: maxCapturedOutput}

	timeout := la.Timeout
	if timeout <= 0 {
		timeout = defaultExecTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdArr[0], cmdArr[1:]...)
	// Bound how long Wait may keep draining pipes held open by descendants
	// after the context is canceled.
	cmd.WaitDelay = childWaitDelay
	// Child output must not share a stream with the log records: raw lines
	// would break a JSON log. The logger picks a safe destination.
	mw := io.MultiWriter(la.Lg.ChildOutput(), &stdBuffer)

	cmd.Stdout = mw
	cmd.Stderr = mw
	if err = cmd.Run(); err != nil {
		exitcode = 1
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("command timed out after %s: %w", timeout, err)
		}
		var exiterr *exec.ExitError
		if errors.As(err, &exiterr) {
			if code := exiterr.ExitCode(); code > 0 {
				exitcode = code
			}
		}
	}
	by := stdBuffer.Bytes()
	fields := map[string]any{
		"cmd": cmdArr, "error": err, "output": string(by),
	}
	if stdBuffer.Truncated() {
		fields["output_truncated"] = true
	}
	if err != nil {
		la.Lg.Error("exec failed", fields)
	} else {
		la.Lg.Debug("exec successful", fields)
	}
	return exitcode, err
}
