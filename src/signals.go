package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
)

// interruptSignal is one signal that stops a running command, paired with the
// exit code astrolaunch reports for it: 128+signal number, as a shell does.
type interruptSignal struct {
	signal os.Signal
	code   int
}

// interruptWatcher relays the platform's interrupt signals to a context and
// remembers which one arrived, so a running command can be stopped with the
// same signal and the process can exit with the conventional status. A second
// signal closes Force, which kills the command instead of waiting out its grace.
type interruptWatcher struct {
	ctx    context.Context
	cancel context.CancelFunc
	ch     chan os.Signal
	force  chan struct{}
	codes  map[os.Signal]int
	once   sync.Once

	forceOnce sync.Once
	mu        sync.Mutex
	sig       os.Signal
	code      int
}

// watchInterrupts starts relaying interrupt signals. Call Stop once the run is
// over, so the default handling applies again.
func watchInterrupts() *interruptWatcher {
	signals := interruptSignals()
	notify := make([]os.Signal, 0, len(signals))
	codes := make(map[os.Signal]int, len(signals))
	for _, s := range signals {
		notify = append(notify, s.signal)
		codes[s.signal] = s.code
	}

	ctx, cancel := context.WithCancel(context.Background())
	w := &interruptWatcher{
		ctx:    ctx,
		cancel: cancel,
		ch:     make(chan os.Signal, 1),
		force:  make(chan struct{}),
		codes:  codes,
	}
	signal.Notify(w.ch, notify...)
	go func() {
		first := true
		for s := range w.ch {
			if first {
				first = false
				w.mu.Lock()
				w.sig = s
				w.code = w.codes[s]
				w.mu.Unlock()
				w.cancel()
				continue
			}
			w.forceOnce.Do(func() { close(w.force) })
		}
	}()
	return w
}

// Stop stops relaying signals and restores the default handling, so a signal
// terminates the process at once. Stop is idempotent.
func (w *interruptWatcher) Stop() {
	w.once.Do(func() {
		signal.Stop(w.ch)
		close(w.ch)
	})
}

// Context is canceled when an interrupt arrives.
func (w *interruptWatcher) Context() context.Context { return w.ctx }

// Force is closed when a second interrupt arrives; it asks a running command to
// be killed without waiting for its grace.
func (w *interruptWatcher) Force() <-chan struct{} { return w.force }

// Signal reports the signal that arrived, or nil.
func (w *interruptWatcher) Signal() os.Signal {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sig
}

// ExitCode reports the conventional exit status for the signal that arrived, or
// zero when none did.
func (w *interruptWatcher) ExitCode() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.code
}
