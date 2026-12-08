//go:build unix

package main

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// TestWatchInterruptsReportsSignal sends real signals to the test process: the
// watcher installs a handler, so the signal cancels the context instead of
// terminating the test.
func TestWatchInterruptsReportsSignal(t *testing.T) {
	tests := []struct {
		name   string
		signal syscall.Signal
		want   int
	}{
		{name: "interrupt", signal: syscall.SIGINT, want: 130},
		{name: "terminate", signal: syscall.SIGTERM, want: 143},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := watchInterrupts()
			defer w.Stop()

			if err := syscall.Kill(os.Getpid(), tc.signal); err != nil {
				t.Fatalf("send %s: %v", tc.name, err)
			}

			select {
			case <-w.Context().Done():
			case <-time.After(5 * time.Second):
				t.Fatal("context was not canceled after the signal")
			}
			if got := w.ExitCode(); got != tc.want {
				t.Fatalf("exit code = %d, want %d", got, tc.want)
			}
			if got := w.Signal(); got != tc.signal {
				t.Fatalf("signal = %v, want %v", got, tc.signal)
			}
		})
	}
}

// TestWatchInterruptsForceOnSecondSignal checks the escalation shortcut: the
// first signal cancels the context, a second one closes Force.
func TestWatchInterruptsForceOnSecondSignal(t *testing.T) {
	w := watchInterrupts()
	defer w.Stop()

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatalf("send interrupt: %v", err)
	}
	select {
	case <-w.Context().Done():
	case <-time.After(5 * time.Second):
		t.Fatal("context was not canceled after the first signal")
	}
	select {
	case <-w.Force():
		t.Fatal("force closed after a single signal")
	default:
	}

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatalf("send second interrupt: %v", err)
	}
	select {
	case <-w.Force():
	case <-time.After(5 * time.Second):
		t.Fatal("force was not closed after the second signal")
	}
}

// TestWatchInterruptsStop checks that stopping is idempotent and leaves no
// signal recorded, which is what main relies on after a normal run.
func TestWatchInterruptsStop(t *testing.T) {
	w := watchInterrupts()
	w.Stop()
	w.Stop() // must not panic or close a closed channel

	if got := w.ExitCode(); got != 0 {
		t.Fatalf("exit code = %d, want 0 without a signal", got)
	}
	if got := w.Signal(); got != nil {
		t.Fatalf("signal = %v, want nil without a signal", got)
	}
}
