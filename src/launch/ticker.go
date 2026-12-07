package launch

import (
	"astrolaunch/src/conf"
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
		la.refreshCalc()
		op.AtTime, err = la.Calc.GetTime(op.At)
		if err != nil {
			la.Lg.Error(
				"operation failed to resolve event",
				map[string]any{"error": err, "operation_name": op.Name},
			)
			return 1
		} else {
			preRange, postRange, rangeErr := parseRanges(op.Range.Pre, op.Range.Post)
			if rangeErr != nil {
				la.Lg.Error(
					"operation failed to parse range",
					map[string]any{"error": rangeErr, "operation_name": op.Name},
				)
				return 1
			}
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
