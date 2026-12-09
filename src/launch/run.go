package launch

import (
	"slices"
	"strings"

	"astrolaunch/src/conf"
)

func (la Launch) WaitAndRun() int {
	if len(la.Conf.Content.Operations) == 0 {
		la.Lg.Error("no operations to wait for", map[string]any{})
		return 1
	}
	if la.Force {
		// Forced runs do not depend on an event window, so waiting for one
		// would only delay commands that are meant to run now.
		return la.run(nil)
	}
	// exec creates all its operations from the same events and range, so the
	// first operation represents the wait condition for the whole invocation.
	waited, code := la.runTicker(la.Conf.Content.Operations[0])
	if code != 0 {
		return code
	}
	return la.run(&waited)
}

func (la Launch) Run() (programExitCode int) {
	return la.run(nil)
}

// run executes every operation. When waited is not nil it is the outcome the
// ticker already matched; every operation uses it instead of evaluating again,
// so a window that closed a moment ago is not turned into a skip. WaitAndRun
// only calls run this way for operations that share one event list and range
// (exec builds one operation per command from the same flags).
//
// For the same reason, operations with an identical event list and range share
// the first evaluation even without a waiter. Otherwise a command that runs
// longer than its window would make every command after it see a different now
// and be skipped, although they were all started for the same event.
func (la Launch) run(waited *operationOutcome) (programExitCode int) {
	var (
		sharedOutcome operationOutcome
		sharedEvents  []string
		sharedRange   conf.Range
		sharedSet     bool
	)
	for _, op := range la.Conf.Content.Operations {
		if err := la.context().Err(); err != nil {
			la.Lg.Warn(
				"run interrupted",
				map[string]any{"error": err, "operation_name": op.Name},
			)
			if programExitCode == 0 {
				programExitCode = la.interruptExitCode()
			}
			break
		}
		la.refreshCalc()

		preRange, postRange, rangeErr := parseRanges(op.Range.Pre, op.Range.Post)
		if rangeErr != nil {
			if programExitCode == 0 {
				programExitCode = 1
			}
			la.Lg.Error(
				"operation failed to parse range",
				map[string]any{"error": rangeErr, "operation_name": op.Name},
			)
			continue
		}

		var outcome operationOutcome
		switch {
		case waited != nil && !la.Force:
			outcome = *waited
		case !la.Force && sharedSet && slices.Equal(op.Events, sharedEvents) && op.Range == sharedRange:
			// All commands of one exec invocation share a trigger. Reuse its
			// outcome so a command that outlives the window cannot turn the
			// following commands into skips.
			outcome = sharedOutcome
		default:
			outcome = la.evaluateOperation(op, preRange, postRange)
			if !la.Force {
				sharedOutcome = outcome
				sharedEvents = slices.Clone(op.Events)
				sharedRange = op.Range
				sharedSet = true
			}
		}
		if outcome.Err != nil && !la.Force {
			if programExitCode == 0 {
				programExitCode = 1
			}
			la.Lg.Error(
				"operation failed to resolve event",
				map[string]any{"error": outcome.Err, "operation_name": op.Name},
			)
			continue
		}

		if outcome.Matched || la.Force {
			fields := la.printOpStatus(op, outcome)
			if la.Force {
				fields["forced"] = true
				la.Lg.Info("exec operation forced", fields)
			} else {
				la.Lg.Info("exec operation", fields)
			}
			exitcode, execErr := la.execute(op.Exec)
			if execErr != nil && exitcode == 0 {
				exitcode = 1
			}
			if exitcode != 0 && programExitCode == 0 {
				programExitCode = exitcode
			}
		} else {
			la.Lg.Info("skip operation", la.printOpStatus(op, outcome))
		}
	}
	return
}

func (la Launch) printOpStatus(op conf.Operation, outcome operationOutcome) map[string]any {
	fields := map[string]any{
		"name": op.Name, "event": strings.Join(op.Events, ","),
		"at_time": outcome.Best.At,
		"lat":     la.Calc.Location.Lat, "lon": la.Calc.Location.Lon,
		"exec": op.Exec, "range": op.Range,
		"diff": outcome.Best.Diff, "fits": outcome.Matched,
	}
	if len(op.Events) > 1 {
		events := make(map[string]any, len(outcome.Statuses))
		for _, status := range outcome.Statuses {
			if status.Err != nil {
				events[status.Selector] = status.Err.Error()
			} else {
				events[status.Selector] = status.At
			}
		}
		fields["events"] = events
		if outcome.Matched {
			fields["matched_event"] = outcome.Best.Selector
		}
	}
	return fields
}
