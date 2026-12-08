//go:build unix

package launch

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestKillProcessGroupReportsDoneAfterWait pins the contract exec relies on:
// once the command is reaped, Cancel must report os.ErrProcessDone and leave
// other processes alone.
func TestKillProcessGroupReportsDoneAfterWait(t *testing.T) {
	argv := helperArgv(t, "exit42")
	cmd := exec.Command(argv[0], argv[1:]...)
	configureProcess(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	err := cmd.Wait()
	var exiterr *exec.ExitError
	if !errors.As(err, &exiterr) || exiterr.ExitCode() != 42 {
		t.Fatalf("wait = %v, want exit status 42", err)
	}

	if err := killProcessGroup(cmd); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("killProcessGroup after Wait = %v, want os.ErrProcessDone", err)
	}
	if err := signalProcessGroup(cmd, syscall.SIGTERM); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("signalProcessGroup after Wait = %v, want os.ErrProcessDone", err)
	}
}

// TestRunCmdDoesNotWaitForBackgroundDescendant covers the daemon case: the
// command exits, a descendant keeps the output descriptor, and the run must
// still succeed without waiting for that descendant.
func TestRunCmdDoesNotWaitForBackgroundDescendant(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	// Register the cleanup before anything can fail, so the background child
	// never outlives a failing test.
	t.Cleanup(func() { killFromPidFile(pidFile) })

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
}

// TestRunCmdTimeoutKillsDescendants covers the timeout path: the deadline has
// passed, so the command and the processes it started are killed at once, even
// when they ignore SIGTERM.
func TestRunCmdTimeoutKillsDescendants(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "survived")
	la := testLaunch(t)
	la.Timeout = 300 * time.Millisecond

	code, err := la.runCmd([]string{"sh", "-c", "trap '' TERM; " + descendantScript(marker)})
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

// TestRunCmdCancelKillsDescendants covers cancellation without a known signal:
// the process group is killed, so nothing survives.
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

	code, err := la.runCmd([]string{"sh", "-c", descendantScript(marker)})
	if err == nil {
		t.Fatal("runCmd succeeded, want an interruption error")
	}
	if code == 0 {
		t.Fatal("runCmd exit code = 0, want nonzero")
	}
	if !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("runCmd error = %v, want an interruption", err)
	}
	assertNoMarker(t, marker)
}

// TestRunCmdForwardsInterruptSignal covers the signal path: the command gets the
// signal that stopped astrolaunch, so it can clean up before exiting.
func TestRunCmdForwardsInterruptSignal(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "cleaned")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := testLaunch(t)
	la.Ctx = ctx
	la.Timeout = 30 * time.Second
	la.InterruptSignal = func() os.Signal { return syscall.SIGTERM }
	la.InterruptExitCode = func() int { return 143 }

	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	script := "trap 'echo cleaned > " + marker + "; exit 0' TERM; sleep 30 & wait"
	code, err := la.runCmd([]string{"sh", "-c", script})
	elapsed := time.Since(start)

	if !errors.Is(err, ErrInterrupted) {
		t.Fatalf("runCmd error = %v, want ErrInterrupted", err)
	}
	if strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("runCmd error = %v, want a clean interruption", err)
	}
	// The trap ran, so the command got SIGTERM rather than SIGKILL.
	waitForMarker(t, marker)
	if code != 143 {
		t.Fatalf("runCmd code = %d, want 143", code)
	}
	if elapsed >= interruptGrace {
		t.Fatalf("runCmd took %s, want the command to exit on the signal", elapsed)
	}
}

// TestRunCmdSweepsGroupAfterCommandExit covers the supervisor case: the command
// exits on the forwarded signal, its descendant ignores it, and the group is
// swept so nothing is left running.
func TestRunCmdSweepsGroupAfterCommandExit(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "survived")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := testLaunch(t)
	la.Ctx = ctx
	la.Timeout = 30 * time.Second
	la.InterruptSignal = func() os.Signal { return syscall.SIGTERM }
	la.InterruptExitCode = func() int { return 143 }

	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	script := "trap 'exit 0' TERM; sh -c \"trap '' TERM; sleep 1; echo survived > " + marker + "\" & wait"
	code, err := la.runCmd([]string{"sh", "-c", script})
	if !errors.Is(err, ErrInterrupted) {
		t.Fatalf("runCmd error = %v, want ErrInterrupted", err)
	}
	if code != 143 {
		t.Fatalf("runCmd code = %d, want 143", code)
	}
	assertNoMarker(t, marker)
}

// TestRunCmdKeepsCommandStatusOnInterrupt keeps a status the command chose while
// handling the signal; only a command that dies of the signal reports 128+signal.
func TestRunCmdKeepsCommandStatusOnInterrupt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := testLaunch(t)
	la.Ctx = ctx
	la.Timeout = 30 * time.Second
	la.InterruptSignal = func() os.Signal { return syscall.SIGTERM }
	la.InterruptExitCode = func() int { return 143 }

	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	script := "trap 'exit 42' TERM; sleep 30 & wait"
	code, err := la.runCmd([]string{"sh", "-c", script})
	if err == nil {
		t.Fatal("runCmd succeeded, want an error")
	}
	if code != 42 {
		t.Fatalf("runCmd code = %d, want the command's own status 42", code)
	}
}

// TestRunCmdKillsAfterInterruptGrace covers a command that ignores the forwarded
// signal: its group is force-killed once the grace has passed.
func TestRunCmdKillsAfterInterruptGrace(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "survived")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	la := testLaunch(t)
	la.Ctx = ctx
	la.Timeout = 30 * time.Second
	la.InterruptSignal = func() os.Signal { return syscall.SIGTERM }
	la.InterruptExitCode = func() int { return 143 }

	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()

	// The shell ignores SIGTERM, and so does the grandchild that would write the
	// marker; only the escalated kill can stop them.
	script := "trap '' TERM; sh -c \"sleep 3; echo survived > " + marker + "\" & wait"
	start := time.Now()
	code, err := la.runCmd([]string{"sh", "-c", script})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("runCmd succeeded, want an interruption error")
	}
	if code != 143 {
		t.Fatalf("runCmd code = %d, want 143", code)
	}
	if elapsed < interruptGrace {
		t.Fatalf("runCmd returned after %s, before the grace expired", elapsed)
	}
	if elapsed > interruptGrace+5*time.Second {
		t.Fatalf("runCmd returned after %s, want a bounded grace", elapsed)
	}
	assertNoMarker(t, marker)
}

// descendantScript starts a grandchild that writes marker after a short delay.
// The outer shell waits, so a timeout or signal must reach the whole group for
// the marker to stay absent.
func descendantScript(marker string) string {
	return `sh -c "sleep 1; echo survived > ` + marker + `" & wait`
}

// waitForMarker waits until the marker exists.
func waitForMarker(t *testing.T, marker string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s was not written", marker)
}

// killFromPidFile terminates the process named by an earlier "echo $!" write,
// ignoring a file that is missing or unreadable.
func killFromPidFile(path string) {
	by, err := os.ReadFile(path)
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(by)))
	if err != nil || pid <= 0 {
		return
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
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
