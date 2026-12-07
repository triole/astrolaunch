package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"time"

	"github.com/triole/logseal"
)

type Launch struct {
	Conf    conf.Conf
	Calc    calc.Calc
	Lg      logseal.Logseal
	Timeout time.Duration
}

func Init(conf conf.Conf, calc calc.Calc, lg logseal.Logseal) (la Launch) {
	return Launch{
		Conf:    conf,
		Calc:    calc,
		Lg:      lg,
		Timeout: defaultExecTimeout,
	}
}

func new() (la Launch) {
	la.Lg = logseal.Init()
	la.Timeout = defaultExecTimeout
	return
}
