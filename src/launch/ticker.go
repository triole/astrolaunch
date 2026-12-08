package launch

import (
	"errors"
	"time"

	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
)

func (la Launch) runTicker(op conf.Operation) int {
	preRange, postRange, rangeErr := parseRanges(op.Range.Pre, op.Range.Post)
	if rangeErr != nil {
		la.Lg.Error(
			"operation failed to parse range",
			map[string]any{"error": rangeErr, "operation_name": op.Name},
		)
		return 1
	}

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
		outcome := la.evaluateOperation(op, preRange, postRange)
		if outcome.Err != nil {
			if !errors.Is(outcome.Err, calc.ErrEventUnavailable) {
				la.Lg.Error(
					"operation failed to resolve event",
					map[string]any{"error": outcome.Err, "operation_name": op.Name},
				)
				return 1
			}
			la.Lg.Debug(
				"event unavailable, waiting",
				map[string]any{"error": outcome.Err, "operation_name": op.Name},
			)
		} else {
			if outcome.Matched {
				return 0
			}
			la.Lg.Debug(
				"waiting for event window",
				map[string]any{
					"time": la.Conf.Now.Local, "diff": outcome.Best.Diff,
					"event": outcome.Best.Selector,
				},
			)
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
