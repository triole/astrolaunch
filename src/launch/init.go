package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/logger"
	"time"
)

type Launch struct {
	Conf    conf.Conf
	Calc    calc.Calc
	Lg      *logger.Logger
	Timeout time.Duration
	MaxWait time.Duration
}

const defaultMaxWait = 6 * time.Hour

func Init(conf conf.Conf, calc calc.Calc, lg *logger.Logger) (la Launch) {
	return Launch{
		Conf:    conf,
		Calc:    calc,
		Lg:      lg,
		Timeout: defaultExecTimeout,
		MaxWait: defaultMaxWait,
	}
}

func new() (la Launch) {
	la.Lg, _ = logger.NewLogger("info", "", false, "auto")
	la.Timeout = defaultExecTimeout
	la.MaxWait = defaultMaxWait
	return
}
