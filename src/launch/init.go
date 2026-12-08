package launch

import (
	"context"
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
	Ctx       context.Context
	Timeout   time.Duration
	MaxWait   time.Duration
	CalcReady bool // refresh Calc with current time before use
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
