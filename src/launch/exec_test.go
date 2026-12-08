package launch

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

const helperModeEnv = "ASTROLAUNCH_TEST_EXEC_HELPER"

// TestExecHelperProcess is a helper, not a test: runCmd starts this test binary
// as a child, which exercises the exec path on every platform without a shell.
func TestExecHelperProcess(t *testing.T) {
	switch os.Getenv(helperModeEnv) {
	case "":
		t.Skip("helper process only")
	case "exit42":
		os.Exit(42)
	case "sleep":
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
}

// helperArgv returns a command that re-runs this test binary in helper mode.
func helperArgv(t *testing.T, mode string) []string {
	t.Helper()
	t.Setenv(helperModeEnv, mode)
	return []string{os.Args[0], "-test.run=^TestExecHelperProcess$"}
}

// TestRunCmdReportsChildExitCode keeps the exit status propagation in place.
func TestRunCmdReportsChildExitCode(t *testing.T) {
	la := testLaunch(t)

	code, err := la.runCmd(helperArgv(t, "exit42"))
	if err == nil {
		t.Fatal("runCmd succeeded, want an error")
	}
	if code != 42 {
		t.Fatalf("runCmd code = %d, want 42", code)
	}
}

// TestRunCmdCancellationStopsCommand covers the interrupt path: cancelling the
// context terminates the running command. It runs on every platform, so the
// killProcessGroup implementation compiled for that platform is exercised.
func TestRunCmdCancellationStopsCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := testLaunch(t)
	la.Ctx = ctx
	la.Timeout = 30 * time.Second

	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	code, err := la.runCmd(helperArgv(t, "sleep"))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("runCmd succeeded, want an interruption error")
	}
	if code == 0 {
		t.Fatal("runCmd exit code = 0, want nonzero")
	}
	if !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("runCmd error = %v, want an interruption", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("runCmd returned after %s, want it to stop promptly", elapsed)
	}
}

// TestRunCmdForceKillStopsCommand covers the second interrupt: the command is
// killed without waiting for the grace.
func TestRunCmdForceKillStopsCommand(t *testing.T) {
	la := testLaunch(t)
	la.Timeout = 30 * time.Second
	force := make(chan struct{})
	la.ForceKill = force

	go func() {
		time.Sleep(200 * time.Millisecond)
		close(force)
	}()

	start := time.Now()
	code, err := la.runCmd(helperArgv(t, "sleep"))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("runCmd succeeded, want a killed command")
	}
	if code == 0 {
		t.Fatal("runCmd exit code = 0, want nonzero")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("runCmd returned after %s, want the force kill to stop it", elapsed)
	}
}

// TestChildOutputsAreRealFiles pins the invariant runCmd relies on: the command
// inherits descriptors instead of pipes, which is what keeps a surviving
// descendant from stalling or failing the run.
func TestChildOutputsAreRealFiles(t *testing.T) {
	stdout, stderr := testLogger(t).ChildOutputs()
	if stdout == nil || stderr == nil {
		t.Fatalf("ChildOutputs() = %v/%v, want two files", stdout, stderr)
	}
}
