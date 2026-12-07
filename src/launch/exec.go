package launch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/triole/logseal"
)

const defaultExecTimeout = 120 * time.Second

func (la Launch) execute(cmds [][]string) (output []byte, exitcode int, err error) {
	for _, cmdArr := range cmds {
		if la.Conf.DryRun {
			continue
		}
		out, code, cmdErr := la.runCmd(cmdArr)
		output = out
		if cmdErr != nil && err == nil {
			err = cmdErr
		}
		if code != 0 && exitcode == 0 {
			exitcode = code
		}
	}
	return
}

func (la Launch) runCmd(cmdArr []string) ([]byte, int, error) {
	var err error
	var exitcode int
	var stdBuffer bytes.Buffer

	timeout := la.Timeout
	if timeout <= 0 {
		timeout = defaultExecTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdArr[0], cmdArr[1:]...)
	// mw := io.MultiWriter(&stdBuffer)
	mw := io.MultiWriter(os.Stdout, &stdBuffer)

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
	if err != nil {
		la.Lg.IfErrError(
			"exec failed",
			logseal.F{"cmd": cmdArr, "error": err, "output": string(by)},
		)
	} else {
		la.Lg.Debug(
			"exec successful",
			logseal.F{"cmd": cmdArr, "error": err, "output": string(by)},
		)
	}
	return by, exitcode, err
}
