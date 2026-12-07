package launch

import (
	"astrolaunch/src/conf"
	"time"
)

func (la Launch) WaitAndRun() int {
	if len(la.Conf.Content.Operations) == 0 {
		la.Lg.Error("no operations to wait for", map[string]any{})
		return 1
	}
	// exec creates all its operations from the same event and range, so the
	// first operation represents the wait condition for the whole invocation.
	if code := la.runTicker(la.Conf.Content.Operations[0]); code != 0 {
		return code
	}
	return la.Run()
}

func (la Launch) Run() (programExitCode int) {
	for _, op := range la.Conf.Content.Operations {
		var err error
		var diff time.Duration
		fits := false

		la.refreshCalc()
		op.AtTime, err = la.Calc.GetTime(op.At)
		if err != nil {
			if programExitCode == 0 {
				programExitCode = 1
			}
			la.Lg.Error(
				"operation failed to resolve event",
				map[string]any{"error": err, "operation_name": op.Name},
			)
		} else {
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
			diff, fits = la.calcRangeDiff(
				op.AtTime, la.Conf.Now.UTC, preRange, postRange,
			)
			if fits {
				la.Lg.Info("exec operation", la.printOpStatus(op, diff, fits))
				_, exitcode, execErr := la.execute(op.Exec)
				if execErr != nil && exitcode == 0 {
					exitcode = 1
				}
				if exitcode != 0 && programExitCode == 0 {
					programExitCode = exitcode
				}
			} else {
				la.Lg.Info("skip operation", la.printOpStatus(op, diff, fits))
			}
		}
	}
	return
}

func (la Launch) printOpStatus(op conf.Operation, diff time.Duration, fits bool) map[string]any {
	return map[string]any{
		"name": op.Name, "at_str": op.At, "at_time": op.AtTime,
		"lat": la.Calc.Location.Lat, "lon": la.Calc.Location.Lon,
		"exec": op.Exec, "range": op.Range,
		"diff": diff, "fits": fits,
	}
}
