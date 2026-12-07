package main

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/conf"
	"astrolaunch/src/geo"
	"astrolaunch/src/launch"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/triole/logseal"
)

func main() {
	parseArgs()
	lg := logseal.Init(cli.LogLevel, cli.LogFile, cli.LogNoColors, cli.LogJSON)
	execTimeout, timeoutErr := time.ParseDuration(cli.ExecTimeout)
	if timeoutErr == nil && execTimeout <= 0 {
		timeoutErr = errors.New("exec timeout must be greater than zero")
	}
	lg.IfErrFatal(
		"invalid exec timeout, use a duration like 30s or 2m",
		logseal.F{"error": timeoutErr, "value": cli.ExecTimeout},
	)
	cnf := conf.Init(cli.Conf, cli.DryRun, lg)
	cnf.OpsFilter = cli.Ops.Filter
	cnf.ReadConf()
	locationSet := false
	if cli.Action == "exec" && cli.Exec.Location != "" {
		lat, lon, locErr := parseLocation(cli.Exec.Location)
		lg.IfErrFatal(
			"invalid location, use lat:lon",
			logseal.F{"error": locErr, "value": cli.Exec.Location},
		)
		cnf.Content.Location.Lat = lat
		cnf.Content.Location.Lon = lon
		locationSet = true
	}
	if !locationSet && cnf.Content.Location.Lat == 0 && cnf.Content.Location.Lon == 0 {
		lat, lon, source := geo.FromTimezone()
		cnf.Content.Location.Lat = lat
		cnf.Content.Location.Lon = lon
		lg.Info(
			"no location configured, using system timezone",
			logseal.F{"lat": lat, "lon": lon, "source": source},
		)
	}
	clc := calc.Init(
		cnf.Now.UTC, cnf.Content.Location.Lat, cnf.Content.Location.Lon,
	)

	switch cli.Action {
	case "calc":
		var add int
		var res []calc.Calc
		if cli.Calc.Date != "" {
			tim, err := time.Parse("20060102", cli.Calc.Date)
			lg.IfErrFatal(
				"can not parse date string, use format YYYYMMDD",
				logseal.F{"error": err, "string": cli.Calc.Date},
			)
			cnf.SetNow(tim)
		}
		for i := 0; i <= cli.Calc.Range; i++ {
			add = 1
			if i == 0 {
				add = 0
			}
			cnf.SetNow(cnf.Now.Local.AddDate(0, 0, add))
			clc = calc.Init(
				cnf.Now.UTC, cnf.Content.Location.Lat, cnf.Content.Location.Lon,
			)
			res = append(res, clc)
		}
		if cli.Calc.Range == 0 {
			pprint(res[0])
		} else {
			pprint(res)
		}
		os.Exit(0)
	case "exec":
		if len(cli.Exec.Cmd) == 0 {
			lg.IfErrFatal(
				"no command given, provide a command to execute after the flags",
				logseal.F{"error": errors.New("empty exec command")},
			)
		}
		var op conf.Operation
		op.Exec = [][]string{cli.Exec.Cmd}
		op.At = cli.Exec.At
		op.Range.Pre = cli.Exec.Pre
		op.Range.Post = cli.Exec.Post
		cnf.Content.Operations = append(cnf.Content.Operations, op)
	case "list":
		printEventKeys("sun", clc.Sun)
		printEventKeys("moon", clc.Moon)
	case "ops":
		cnf.ReadOps()
		lg.Info(
			"run "+appName, logseal.F{
				"config": cnf.FileName, "log_level": cli.LogLevel,
			},
		)
		lg.Debug("full config", logseal.F{"config": fmt.Sprintf("%+v", cnf)})
		lg.Debug("astro calculations", logseal.F{"calc": fmt.Sprintf("%+v", clc)})
	}

	var programExitCode int
	la := launch.Init(cnf, clc, lg)
	la.Timeout = execTimeout
	if cli.Exec.Wait {
		programExitCode = la.WaitAndRun()
	} else {
		programExitCode = la.Run()
	}
	lg.Info("done", logseal.F{"occured_errors": programExitCode})
	os.Exit(normalizeExitCode(programExitCode))
}

func pprint(i interface{}) {
	s, _ := json.MarshalIndent(i, "", "  ")
	fmt.Println(string(s))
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
	if math.IsNaN(lat) || lat < -90 || lat > 90 {
		return 0, 0, fmt.Errorf("latitude %v out of range [-90, 90]", lat)
	}
	if math.IsNaN(lon) || lon < -180 || lon > 180 {
		return 0, 0, fmt.Errorf("longitude %v out of range [-180, 180]", lon)
	}
	return lat, lon, nil
}
