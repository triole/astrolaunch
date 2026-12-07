package launch

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"errors"
	"time"
)

func (la Launch) runTicker(op conf.Operation) int {
	var err error
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var timeout <-chan time.Time
	if la.MaxWait > 0 {
		timer := time.NewTimer(la.MaxWait)
		defer timer.Stop()
		timeout = timer.C
	}

	for {
		la.Conf.SetNow(time.Now())
		op.AtTime, err = la.Calc.GetTime(op.At)
		if err != nil {
			la.Lg.Error(
				"operation skipped due to value fetch error",
				map[string]any{"error": err, "operation_name": op.Name},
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
				map[string]any{"time": la.Conf.Now.Local, "diff": diff},
			)
			if fits {
				return 0
			}
		}

		select {
		case <-timeout:
			la.Lg.Error(
				"wait timed out",
				map[string]any{"max_wait": la.MaxWait, "operation_name": op.Name},
			)
			return 1
		case <-ticker.C:
		}
	}
}
