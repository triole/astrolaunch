//go:build unix

package launch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestRunCmdDoesNotWaitForBackgroundDescendant covers the daemon case: the
// command exits, a descendant keeps the output descriptor, and the run must
// still succeed without waiting for that descendant.
func TestRunCmdDoesNotWaitForBackgroundDescendant(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	la := testLaunch(t)
	la.Timeout = 30 * time.Second

	start := time.Now()
	code, err := la.runCmd([]string{"sh", "-c", "sleep 30 & echo $! > " + pidFile})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("runCmd error: %v", err)
	}
	if code != 0 {
		t.Fatalf("runCmd code = %d, want 0", code)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("runCmd waited %s for a background child", elapsed)
	}

	// The background child is meant to outlive the command; stop it here.
	pid := readPid(t, pidFile)
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
}

// TestRunCmdTimeoutKillsDescendants covers the timeout path: the command and the
// processes it started must be gone afterwards.
func TestRunCmdTimeoutKillsDescendants(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "survived")
	la := testLaunch(t)
	la.Timeout = 300 * time.Millisecond

	code, err := la.runCmd([]string{"sh", "-c", descendantScript(marker)})
	if err == nil {
		t.Fatal("runCmd succeeded, want a timeout error")
	}
	if code == 0 {
		t.Fatal("runCmd exit code = 0, want nonzero")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("runCmd error = %v, want a timeout", err)
	}
	assertNoMarker(t, marker)
}

// TestRunCmdCancelKillsDescendants covers the interrupt path: cancelling the
// context terminates the command and the processes it started.
func TestRunCmdCancelKillsDescendants(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "survived")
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
	code, err := la.runCmd([]string{"sh", "-c", descendantScript(marker)})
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
	assertNoMarker(t, marker)
}

// TestRunCmdReportsChildExitCode keeps the exit status propagation in place.
func TestRunCmdReportsChildExitCode(t *testing.T) {
	la := testLaunch(t)

	code, err := la.runCmd([]string{"sh", "-c", "exit 42"})
	if err == nil {
		t.Fatal("runCmd succeeded, want an error")
	}
	if code != 42 {
		t.Fatalf("runCmd code = %d, want 42", code)
	}
}

// TestChildOutputIsRealFile pins the invariant runCmd relies on: the command
// inherits a descriptor instead of a pipe, which is what keeps a surviving
// descendant from stalling or failing the run.
func TestChildOutputIsRealFile(t *testing.T) {
	lg := testLogger(t)
	out := lg.ChildOutput()
	if _, ok := out.(*os.File); !ok {
		t.Fatalf("ChildOutput() = %T, want *os.File", out)
	}
}

// descendantScript starts a grandchild that writes marker after a short delay.
// The outer shell waits, so a timeout or signal must reach the whole group for
// the marker to stay absent.
func descendantScript(marker string) string {
	return `sh -c "sleep 1; echo survived > ` + marker + `" & wait`
}

func readPid(t *testing.T, path string) int {
	t.Helper()
	by, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read pid file: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(by)))
	if err != nil {
		t.Fatalf("parse pid %q: %v", by, err)
	}
	return pid
}

// assertNoMarker gives a descendant that escaped termination time to prove it.
func assertNoMarker(t *testing.T, marker string) {
	t.Helper()
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a descendant survived and wrote its marker")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat marker: %v", err)
	}
}
