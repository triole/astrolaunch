package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"errors"
	"time"

	"github.com/triole/logseal"
)

func (la Launch) runTicker(op conf.Operation) int {
	var err error
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		la.Conf.SetNow(time.Now())
		op.AtTime, err = la.Calc.GetTime(op.At)
		if err != nil {
			la.Lg.Warn(
				"operation skipped to due value fetch error",
				logseal.F{"error": err, "operation_name": op.Name},
			)
			if errors.Is(err, calc.ErrInvalidSelector) {
				return 1
			}
		} else {
			preRange, _ := la.str2dur(op.Range.Pre, true)
			postRange, _ := la.str2dur(op.Range.Post, true)
			diff, fits := la.calcRangeDiff(
				op.AtTime, la.Conf.Now.UTC, preRange, postRange,
			)
			la.Lg.Debug(
				"diff too large, continue to tick",
				logseal.F{"time": la.Conf.Now.Local, "diff": diff},
			)
			if fits {
				return 0
			}
		}
	}
	return 0
}
