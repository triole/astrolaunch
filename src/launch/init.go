package launch

import (
	"context"
	"os"
	"time"

	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/logger"
)

type Launch struct {
	Conf conf.Conf
	Calc calc.Calc
	Lg   *logger.Logger
	// Ctx stops running commands and the wait loop when it is done. A nil Ctx
	// means context.Background(), so callers without a context need no setup.
	Ctx context.Context
	// InterruptSignal, when set, reports the signal that stopped the run. It is
	// forwarded to a running command before the process group is force-killed.
	InterruptSignal func() os.Signal
	// InterruptExitCode, when set, reports the process status for a run stopped
	// by that signal. Nil means 1.
	InterruptExitCode func() int
	// ForceKill, when non-nil and closed, kills a running command at once. It
	// backs a second interrupt, which must not wait out the grace.
	ForceKill <-chan struct{}
	// Force runs every operation without waiting for or matching an event
	// window. Event data is still evaluated for the log, but its result cannot
	// prevent a command from running.
	Force     bool
	Timeout   time.Duration
	MaxWait   time.Duration
	CalcReady bool // refresh Calc with current time before use
}

// interruptSignal returns the signal that stopped the run, if any.
func (la Launch) interruptSignal() os.Signal {
	if la.InterruptSignal == nil {
		return nil
	}
	return la.InterruptSignal()
}

// interruptExitCode returns the exit status for an interrupted run.
func (la Launch) interruptExitCode() int {
	if la.InterruptExitCode == nil {
		return 1
	}
	if code := la.InterruptExitCode(); code != 0 {
		return code
	}
	return 1
}

// context returns the context commands and waits run under.
func (la Launch) context() context.Context {
	if la.Ctx != nil {
		return la.Ctx
	}
	return context.Background()
}

const defaultMaxWait = 6 * time.Hour

func Init(conf conf.Conf, calc calc.Calc, lg *logger.Logger) (la Launch) {
	return Launch{
		Conf:      conf,
		Calc:      calc,
		Lg:        lg,
		Timeout:   defaultExecTimeout,
		MaxWait:   defaultMaxWait,
		CalcReady: true,
	}
}

// refreshCalc updates the current time and reinitializes the astro data when
// the launch has a usable Calc. This lets long waits cross date boundaries.
func (la *Launch) refreshCalc() {
	la.refreshCalcAt(time.Now())
}

func (la *Launch) refreshCalcAt(now time.Time) {
	la.Conf.SetNow(now)
	if !la.CalcReady {
		return
	}
	localNow := la.Conf.Now.Local
	la.Calc = calc.InitAt(
		localNow, calc.LocalDate(localNow, la.Calc.Location.Lon),
		la.Calc.Location.Lat, la.Calc.Location.Lon,
	)
}
