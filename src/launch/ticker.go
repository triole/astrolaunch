package launch

import (
	"errors"
	"time"

	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
)

// maxPoll bounds how long the waiter sleeps before re-evaluating, so a new date
// or a newly available event is picked up without polling every second.
const maxPoll = time.Minute

// runTicker waits until one of the operation's event windows opens. On success it
// returns the matching outcome and 0; otherwise it returns an empty outcome and a
// non-zero exit code.
func (la Launch) runTicker(op conf.Operation) (operationOutcome, int) {
	preRange, postRange, rangeErr := parseRanges(op.Range.Pre, op.Range.Post)
	if rangeErr != nil {
		la.Lg.Error(
			"operation failed to parse range",
			map[string]any{"error": rangeErr, "operation_name": op.Name},
		)
		return operationOutcome{}, 1
	}

	maxWait := la.MaxWait
	if maxWait <= 0 {
		maxWait = defaultMaxWait
	}
	deadline := time.NewTimer(maxWait)
	defer deadline.Stop()
	ctx := la.context()

	unavailableLogged := false
	var armed time.Time // window opening the loop is sleeping towards
	for {
		la.refreshCalc()
		outcome := la.evaluateOperation(op, preRange, postRange)
		if outcome.Err != nil {
			if !errors.Is(outcome.Err, calc.ErrEventUnavailable) {
				la.Lg.Error(
					"operation failed to resolve event",
					map[string]any{"error": outcome.Err, "operation_name": op.Name},
				)
				return operationOutcome{}, 1
			}
			if !unavailableLogged {
				la.Lg.Info(
					"event unavailable, waiting",
					map[string]any{
						"error": outcome.Err, "operation_name": op.Name,
						"max_wait": maxWait,
					},
				)
				unavailableLogged = true
			}
		} else {
			unavailableLogged = false
			if outcome.Matched {
				return outcome, 0
			}
			if !armed.IsZero() && !la.Conf.Now.UTC.Before(armed) {
				// The window we slept for has opened. A fresh evaluation can be a
				// moment late for a zero-width window, so the wait counts as
				// reached rather than as a missed event.
				outcome.Matched = true
				return outcome, 0
			}
			la.Lg.Debug(
				"waiting for event window",
				map[string]any{
					"time": la.Conf.Now.Local, "diff": outcome.Best.Diff,
					"event": outcome.Best.Selector,
				},
			)
		}

		armed = time.Time{}
		delay := maxPoll
		if outcome.Err == nil && !outcome.Best.At.IsZero() {
			open := outcome.Best.At.Add(-preRange)
			if until := open.Sub(la.Conf.Now.UTC); until > 0 {
				armed = open
				if until < delay {
					delay = until
				}
			}
		}

		select {
		case <-deadline.C:
			la.Lg.Error(
				"wait timed out",
				map[string]any{"max_wait": maxWait, "operation_name": op.Name},
			)
			return operationOutcome{}, 1
		case <-ctx.Done():
			la.Lg.Warn(
				"wait interrupted",
				map[string]any{"error": ctx.Err(), "operation_name": op.Name},
			)
			return operationOutcome{}, la.interruptExitCode()
		case <-time.After(delay):
		}
	}
}
