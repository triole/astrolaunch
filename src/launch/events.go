package launch

import (
	"errors"
	"time"

	"astrolaunch/src/conf"
)

// eventStatus is one resolved selector of an operation.
type eventStatus struct {
	Selector string
	At       time.Time
	Diff     time.Duration
	Fits     bool
	Err      error
}

// operationOutcome summarizes the events of an operation. Matched is true when
// at least one event fits the configured range. Best is the matching event
// closest to now, or the nearest resolved event when none matches. Err is set
// only when no event could be resolved at all.
type operationOutcome struct {
	Statuses []eventStatus
	Best     eventStatus
	Matched  bool
	Err      error
}

// evaluateOperation resolves every event of op and evaluates it against the
// operation range. A single operation may have several events; the caller runs
// its command once when any of them matches.
func (la Launch) evaluateOperation(
	op conf.Operation, pre, post time.Duration,
) operationOutcome {
	selectors := op.Selectors()
	if len(selectors) == 0 {
		return operationOutcome{Err: errors.New("operation defines no event")}
	}

	outcome := operationOutcome{Statuses: make([]eventStatus, 0, len(selectors))}
	var matched, nearest *eventStatus
	resolved := 0
	for _, selector := range selectors {
		at, err := la.Calc.GetTime(selector)
		status := eventStatus{Selector: selector, Err: err}
		if err == nil {
			status.At = at
			status.Diff, status.Fits = la.calcRangeDiff(
				at, la.Conf.Now.UTC, pre, post,
			)
			resolved++
			if nearest == nil || absDuration(status.Diff) < absDuration(nearest.Diff) {
				snapshot := status
				nearest = &snapshot
			}
			if status.Fits && (matched == nil || absDuration(status.Diff) < absDuration(matched.Diff)) {
				snapshot := status
				matched = &snapshot
			}
		}
		outcome.Statuses = append(outcome.Statuses, status)
	}

	if resolved == 0 {
		outcome.Err = outcome.Statuses[0].Err
		return outcome
	}
	if matched != nil {
		outcome.Matched = true
		outcome.Best = *matched
	} else {
		outcome.Best = *nearest
	}
	return outcome
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
