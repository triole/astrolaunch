package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/geo"
	"astrolaunch/src/graph"
	"astrolaunch/src/launch"
	"astrolaunch/src/logger"
	"astrolaunch/src/table"

	str2duration "github.com/xhit/go-str2duration/v2"
)

func main() {
	parseArgs()
	lg, lgErr := logger.NewLogger(cli.LogLevel, cli.logFile(), cli.LogJSON, cli.LogColor)
	if lgErr != nil {
		fmt.Fprintf(os.Stderr, "can not initialize logger: %v\n", lgErr)
		os.Exit(1)
	}
	routeDataLogs(lg)
	var execTimeout time.Duration
	if cli.Action == "exec" {
		parsed, err := parseExecTimeout(cli.Exec.ExecTimeout)
		if err != nil {
			lg.Fatal(
				"invalid exec timeout, use a duration like 30s or 2m",
				map[string]any{"error": err, "value": cli.Exec.ExecTimeout},
			)
		}
		execTimeout = parsed
	}
	cnf := conf.Init(cli.DryRun, lg)

	location := ""
	switch cli.Action {
	case "calc":
		location = cli.Calc.Location
	case "exec":
		location = cli.Exec.Location
	case "list":
		location = cli.List.Location
	}
	locationSet := false
	if location != "" {
		lat, lon, locErr := parseLocation(location)
		if locErr != nil {
			lg.Fatal(
				"invalid location, use lat:lon",
				map[string]any{"error": locErr, "value": location},
			)
		}
		cnf.Content.Location.Lat = lat
		cnf.Content.Location.Lon = lon
		locationSet = true
	}
	if !locationSet {
		lat, lon, source, tzErr := geo.FromTimezone()
		if tzErr != nil {
			lg.Warn(
				"system timezone has no coordinates, using latitude 0 and the UTC offset",
				map[string]any{"error": tzErr},
			)
		}
		cnf.Content.Location.Lat = lat
		cnf.Content.Location.Lon = lon
		lg.Debug(
			"no location given, using system timezone",
			map[string]any{"lat": lat, "lon": lon, "source": source},
		)
	}
	clc := calcForNow(cnf.Now.Local, cnf.Content.Location.Lat, cnf.Content.Location.Lon)

	switch cli.Action {
	case "calc":
		if err := validateCalcRange(cli.Calc.Range); err != nil {
			lg.Fatal("invalid range", map[string]any{"error": err, "value": cli.Calc.Range})
		}
		if err := validateCalcEvents(cli.Calc.Event); err != nil {
			lg.Fatal("invalid event", map[string]any{"error": err, "value": cli.Calc.Event})
		}
		count := cli.Calc.Range
		if count < 1 {
			count = 1
		}
		var res []calc.Calc
		dateGiven := cli.Calc.Date != ""
		if dateGiven {
			tim, err := time.Parse("20060102", cli.Calc.Date)
			if err != nil {
				lg.Fatal(
					"can not parse date string, use format YYYYMMDD",
					map[string]any{"error": err, "string": cli.Calc.Date},
				)
			}
			cnf.SetNow(tim)
		}
		for i := 0; i < count; i++ {
			if i > 0 {
				cnf.SetNow(cnf.Now.Local.AddDate(0, 0, 1))
			}
			if dateGiven {
				clc = calc.Init(
					cnf.Now.Local, cnf.Content.Location.Lat, cnf.Content.Location.Lon,
				)
			} else {
				clc = calcForNow(
					cnf.Now.Local, cnf.Content.Location.Lat, cnf.Content.Location.Lon,
				)
			}
			res = append(res, filterCalcEvents(clc, cli.Calc.Event))
		}
		if cli.Calc.Table {
			var out strings.Builder
			for i, c := range res {
				if i > 0 {
					out.WriteString("\n")
				}
				out.WriteString(table.Render(c))
			}
			if _, err := fmt.Print(out.String()); err != nil {
				lg.Fatal("can not print table", map[string]any{"error": err})
			}
			closeLogger(lg)
			os.Exit(0)
		}
		if cli.Calc.Graph {
			var out strings.Builder
			for i, c := range res {
				if i > 0 {
					out.WriteString("\n")
				}
				out.WriteString(graph.Render(c, cli.Calc.Event))
			}
			if _, err := fmt.Print(out.String()); err != nil {
				lg.Fatal("can not print graph", map[string]any{"error": err})
			}
			closeLogger(lg)
			os.Exit(0)
		}
		var printErr error
		if count == 1 {
			printErr = pprint(res[0])
		} else {
			printErr = pprint(res)
		}
		if printErr != nil {
			lg.Fatal("can not print calculation", map[string]any{"error": printErr})
		}
		closeLogger(lg)
		os.Exit(0)
	case "exec":
		if len(cli.Exec.Cmd) == 0 {
			lg.Fatal(
				"no command given, use --cmd",
				map[string]any{"error": errors.New("empty exec command")},
			)
		}
		if err := validateExecEvents(cli.Exec.Event); err != nil {
			lg.Fatal(
				"invalid event",
				map[string]any{"error": err, "value": cli.Exec.Event},
			)
		}
		ops, err := execOperations(
			cli.Exec.Cmd, cli.Exec.Event, cli.Exec.Pre, cli.Exec.Post,
		)
		if err != nil {
			lg.Fatal("invalid exec command", map[string]any{"error": err})
		}
		cnf.Content.Operations = ops
	case "list":
		printEventKeys("sun", clc.Sun)
		printEventKeys("moon", clc.Moon)
		printEventKeys("season", clc.Season)
		closeLogger(lg)
		os.Exit(0)
	}

	var programExitCode int
	la := launch.Init(cnf, clc, lg)
	var interrupts *interruptWatcher
	if cli.Action == "exec" {
		// Interrupting astrolaunch stops the running command and the processes it
		// started: the signal is forwarded to them, and the group is killed if it
		// is still running a moment later.
		interrupts = watchInterrupts()
		la.Ctx = interrupts.Context()
		la.InterruptSignal = interrupts.Signal
		la.InterruptExitCode = interrupts.ExitCode
		la.ForceKill = interrupts.Force()
		la.Force = cli.Exec.Force
	}
	if execTimeout > 0 {
		la.Timeout = execTimeout
	}
	if cli.Action == "exec" {
		maxWait, maxErr := parseMaxWait(cli.Exec.Max)
		if maxErr != nil {
			lg.Fatal(
				"invalid max wait, use a duration like 6h",
				map[string]any{"error": maxErr, "value": cli.Exec.Max},
			)
		}
		la.MaxWait = maxWait
	}
	if cli.Action == "exec" && cli.Exec.Wait {
		programExitCode = la.WaitAndRun()
	} else {
		programExitCode = la.Run()
	}
	if interrupts != nil {
		// The run is over: let a signal terminate the process again.
		interrupts.Stop()
	}
	lg.Info("done", map[string]any{"exit_code": programExitCode})
	closeLogger(lg)
	os.Exit(normalizeExitCode(programExitCode))
}

// closeFailure returns the message to report for a failed Close, or "" when
// the failure was already reported when it happened.
func closeFailure(err error) string {
	var writeErr *logger.WriteError
	if errors.As(err, &writeErr) {
		if writeErr.CloseErr == nil {
			return ""
		}
		return writeErr.CloseErr.Error()
	}
	return err.Error()
}

// closeLogger reports log shutdown failures.
func closeLogger(lg *logger.Logger) {
	if err := lg.Close(); err != nil {
		reportClose(err)
	}
}

// reportClose reports a failed Close, skipping a write failure that the logger
// already reported when it happened.
func reportClose(err error) {
	msg := closeFailure(err)
	if msg == "" {
		return
	}
	if cli.LogJSON {
		line, _ := json.Marshal(map[string]any{
			"time":  time.Now().Format(time.RFC3339Nano),
			"level": "error",
			"msg":   "log close failed: " + msg,
		})
		fmt.Fprintln(os.Stderr, string(line))
		return
	}
	fmt.Fprintf(os.Stderr, "log close failed: %s\n", escapeCloseMessage(msg))
}

// escapeCloseMessage keeps a shutdown diagnostic on one line.
func escapeCloseMessage(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if unicode.IsControl(r) {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func pprint(i any) error {
	s, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(s))
	return err
}

// routeDataLogs keeps stdout for command output when calc or list is writing
// machine-readable data. A log destination the user asked for is still honored.
func routeDataLogs(lg *logger.Logger) {
	if cli.Action != "calc" && cli.Action != "list" {
		return
	}
	if cli.LogFile != nil {
		return
	}
	lg.SetOutput(os.Stderr)
}

func printEventKeys(prefix string, events map[string]time.Time) {
	keys := make([]string, 0, len(events))
	for k := range events {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s.%s\n", prefix, k)
	}
}

// normalizeExitCode keeps the process status in the 0-255 range; on Unix a
// larger value is truncated, so a nonzero code could otherwise become 0.
func normalizeExitCode(code int) int {
	if code < 0 {
		return 1
	}
	if code > 255 {
		return 255
	}
	return code
}

func parseLocation(value string) (lat, lon float64, err error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected lat:lon, got %q", value)
	}
	lat, err = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid latitude %q: %w", parts[0], err)
	}
	lon, err = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid longitude %q: %w", parts[1], err)
	}
	if err := conf.ValidateLocation(lat, lon); err != nil {
		return 0, 0, err
	}
	return lat, lon, nil
}

// execOperations turns each --cmd value into its own operation, so multiple
// commands can run at the same events in one invocation. Each operation
// carries the full event list and executes once when any event matches.
func execOperations(
	cmds []string, events []string, pre, post string,
) ([]conf.Operation, error) {
	if len(events) == 0 {
		return nil, errors.New("no event given, use --event")
	}
	if err := conf.ValidateRange("pre", pre); err != nil {
		return nil, err
	}
	if err := conf.ValidateRange("post", post); err != nil {
		return nil, err
	}
	eventList, err := calc.ExpandSelectors(events)
	if err != nil {
		return nil, err
	}
	ops := make([]conf.Operation, 0, len(cmds))
	for i, raw := range cmds {
		argv, err := splitCommand(raw)
		if err != nil {
			return nil, fmt.Errorf("command %d %q: %w", i+1, raw, err)
		}
		if len(argv) == 0 {
			return nil, fmt.Errorf("command %d %q is empty", i+1, raw)
		}
		if argv[0] == "" {
			return nil, fmt.Errorf("command %d %q has an empty executable", i+1, raw)
		}
		ops = append(ops, conf.Operation{
			Name:   fmt.Sprintf("cmd%d", i+1),
			Events: eventList,
			Range:  conf.Range{Pre: pre, Post: post},
			Exec:   [][]string{argv},
		})
	}
	return ops, nil
}

// validateExecEvents checks that each selector is syntactically valid. Whether
// an event has a time for the current date is evaluated when running; with
// --wait an unavailable event is retried until the wait limit.
func validateExecEvents(events []string) error {
	if len(events) == 0 {
		return errors.New("no event given, use --event")
	}
	return validateSelectors(events)
}

// validateCalcEvents checks the optional calc event filter. Unlike exec, an
// empty list is valid and prints every available event.
func validateCalcEvents(events []string) error {
	return validateSelectors(events)
}

func validateSelectors(events []string) error {
	_, err := calc.ExpandSelectors(events)
	return err
}

// filterCalcEvents keeps only the selected astro events in a calculation. The
// selectors are validated before the calculation runs; an event without a time
// for the date stays absent, as it is in unfiltered calc output.
func filterCalcEvents(c calc.Calc, selectors []string) calc.Calc {
	if len(selectors) == 0 {
		return c
	}
	expanded, err := calc.ExpandSelectors(selectors)
	if err != nil {
		return c
	}
	sun := make(map[string]time.Time, len(c.Sun))
	moon := make(map[string]time.Time, len(c.Moon))
	season := make(map[string]time.Time, len(c.Season))
	for _, selector := range expanded {
		source, event, err := calc.ParseSelector(selector)
		if err != nil {
			continue
		}
		switch source {
		case "sun":
			if at, ok := c.Sun[event]; ok {
				sun[event] = at
			}
		case "moon":
			if at, ok := c.Moon[event]; ok {
				moon[event] = at
			}
		case "season":
			if at, ok := c.Season[event]; ok {
				season[event] = at
			}
		}
	}
	c.Sun = sun
	c.Moon = moon
	c.Season = season
	return c
}

// calcForNow calculates events for the location-local calendar date of now,
// while keeping now as the timestamp in the result.
func calcForNow(now time.Time, lat, lon float64) calc.Calc {
	return calc.InitAt(now, calc.LocalDate(now, lon), lat, lon)
}

// maxCalcRange bounds --range; a decade of daily calculations is far more than
// anyone prints, and the JSON output grows linearly.
const maxCalcRange = 3660

func validateCalcRange(value int) error {
	switch {
	case value < 0:
		return errors.New("range must not be negative")
	case value > maxCalcRange:
		return fmt.Errorf("range %d is larger than the maximum of %d days", value, maxCalcRange)
	}
	return nil
}

// parseExecTimeout accepts the same duration syntax as the range flags, so
// "1d" works here as it does for --pre, --post and --max.
func parseExecTimeout(value string) (time.Duration, error) {
	dur, err := str2duration.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	if dur <= 0 {
		return 0, errors.New("exec timeout must be greater than zero")
	}
	return dur, nil
}

func parseMaxWait(value string) (time.Duration, error) {
	dur, err := str2duration.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	if dur <= 0 {
		return 0, errors.New("max wait must be greater than zero")
	}
	return dur, nil
}
