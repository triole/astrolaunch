package main

import (
	"astrolaunch/src/calc"
	"astrolaunch/src/logger"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCloseFailure(t *testing.T) {
	write := errors.New("write failed")
	closeErr := errors.New("already closed")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "plain", err: errors.New("disk full"), want: "disk full"},
		{name: "reported write", err: &logger.WriteError{Err: write}, want: ""},
		{name: "write plus close", err: &logger.WriteError{Err: write, CloseErr: closeErr}, want: "already closed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := closeFailure(tc.err); got != tc.want {
				t.Fatalf("closeFailure(%v) = %q, want %q", tc.err, got, tc.want)
			}
		})
	}
}

func TestReportCloseJSON(t *testing.T) {
	oldJSON, oldErr := cli.LogJSON, os.Stderr
	cli.LogJSON = true

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	t.Cleanup(func() {
		os.Stderr = oldErr
		cli.LogJSON = oldJSON
		_ = w.Close()
		_ = r.Close()
	})

	reportClose(&logger.WriteError{
		Err:      errors.New("write failed"),
		CloseErr: errors.New("close failed"),
	})

	os.Stderr = oldErr
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	by, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	line := strings.TrimSpace(string(by))
	if !json.Valid([]byte(line)) {
		t.Fatalf("close report is not JSON: %q", line)
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("unmarshal close report: %v", err)
	}
	if entry["level"] != "error" {
		t.Fatalf("close report level = %#v", entry["level"])
	}
	if msg, _ := entry["msg"].(string); !strings.Contains(msg, "close failed") {
		t.Fatalf("close report msg = %q", msg)
	}
}

func TestReportCloseTextEscapesNewlines(t *testing.T) {
	oldJSON, oldErr := cli.LogJSON, os.Stderr
	cli.LogJSON = false

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	t.Cleanup(func() {
		os.Stderr = oldErr
		cli.LogJSON = oldJSON
		_ = w.Close()
		_ = r.Close()
	})

	reportClose(errors.New("boom\nfake"))

	os.Stderr = oldErr
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	by, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	got := string(by)
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("close report contains raw newlines: %q", got)
	}
	if !strings.Contains(got, `boom\nfake`) {
		t.Fatalf("close report not escaped: %q", got)
	}
}

// fallbackLogPresent reports whether either valid no-location fallback was
// logged. Systems without timezone tables log a warning; systems with them log
// a debug record.
func fallbackLogPresent(text string) bool {
	return strings.Contains(text, "no location given") ||
		strings.Contains(text, "system timezone has no coordinates")
}

func TestListStdoutHasOnlyKeys(t *testing.T) {
	if os.Getenv("ASTROLAUNCH_LIST_HELPER") == "1" {
		os.Args = []string{"astrolaunch", "list", "--log-level", "debug"}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestListStdoutHasOnlyKeys$")
	cmd.Env = append(os.Environ(), "ASTROLAUNCH_LIST_HELPER=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("list helper failed: %v\n%s", err, stderr.String())
	}
	text := string(out)
	for _, want := range []string{"sun.solar_noon", "moon.rise"} {
		if !strings.Contains(text, want) {
			t.Fatalf("list output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(text, "INFO") || strings.Contains(text, "done") {
		t.Fatalf("list wrote log records to stdout:\n%s", out)
	}
	if !fallbackLogPresent(stderr.String()) {
		t.Fatalf("fallback log was not written to stderr: %q", stderr.String())
	}
}

func TestCalcStdoutIsJSONWithoutLocation(t *testing.T) {
	if os.Getenv("ASTROLAUNCH_CALC_HELPER") == "1" {
		os.Args = []string{"astrolaunch", "calc", "--log-level", "debug", "-d", "20241112"}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcStdoutIsJSONWithoutLocation$")
	cmd.Env = append(os.Environ(), "ASTROLAUNCH_CALC_HELPER=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}
	if !json.Valid(out) {
		t.Fatalf("calc stdout is not valid JSON:\n%s", out)
	}
	if !fallbackLogPresent(stderr.String()) {
		t.Fatalf("fallback log was not written to stderr: %q", stderr.String())
	}
}

func TestFilterCalcEvents(t *testing.T) {
	dawn := time.Date(2024, 6, 1, 4, 3, 0, 0, time.UTC)
	dusk := time.Date(2024, 6, 1, 22, 8, 0, 0, time.UTC)
	rise := time.Date(2024, 6, 1, 0, 33, 0, 0, time.UTC)
	equinox := time.Date(2024, 9, 22, 12, 44, 0, 0, time.UTC)
	solstice := time.Date(2024, 12, 21, 9, 21, 0, 0, time.UTC)
	c := calc.Calc{
		Sun:    map[string]time.Time{"dawn": dawn, "dusk": dusk},
		Moon:   map[string]time.Time{"rise": rise},
		Season: map[string]time.Time{"equinox": equinox, "winter_solstice": solstice},
	}

	got := filterCalcEvents(c, []string{"sun.dawn", "moon.rise", "season.winter_solstice", "sun.night"})
	if len(got.Sun) != 1 || !got.Sun["dawn"].Equal(dawn) {
		t.Fatalf("filtered sun = %v, want only dawn", got.Sun)
	}
	if len(got.Moon) != 1 || !got.Moon["rise"].Equal(rise) {
		t.Fatalf("filtered moon = %v, want only rise", got.Moon)
	}
	if len(got.Season) != 1 || !got.Season["winter_solstice"].Equal(solstice) {
		t.Fatalf("filtered season = %v, want only solstice", got.Season)
	}

	all := filterCalcEvents(c, nil)
	if len(all.Sun) != 2 || len(all.Moon) != 1 || len(all.Season) != 2 {
		t.Fatalf(
			"unfiltered calc = sun %d/moon %d/season %d, want 2/1/2",
			len(all.Sun), len(all.Moon), len(all.Season),
		)
	}

	sunOnly := filterCalcEvents(c, []string{"sun"})
	if len(sunOnly.Sun) != 2 || len(sunOnly.Moon) != 0 || len(sunOnly.Season) != 0 {
		t.Fatalf(
			"sun filter = sun %d/moon %d/season %d, want 2/0/0",
			len(sunOnly.Sun), len(sunOnly.Moon), len(sunOnly.Season),
		)
	}
}

func TestCalcEventFilterCLI(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_EVENT_HELPER"
	if os.Getenv(helperEnv) == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-l", "52.5200066:13.404954", "-d", "20240601",
			"-e", "sun.dawn", "-e", "moon.rise",
		}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcEventFilterCLI$")
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}

	var got calc.Calc
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("calc stdout is not a calculation: %v\n%s", err, out)
	}
	if len(got.Sun) != 1 || got.Sun["dawn"].IsZero() {
		t.Fatalf("calc sun = %v, want only dawn", got.Sun)
	}
	if len(got.Moon) != 1 || got.Moon["rise"].IsZero() {
		t.Fatalf("calc moon = %v, want only rise", got.Moon)
	}
}

func TestCalcAlwaysPrintsNextSeason(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_SEASON_HELPER"
	if os.Getenv(helperEnv) == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-l", "52.5200066:13.404954", "-d", "20240601",
		}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcAlwaysPrintsNextSeason$")
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}

	var got calc.Calc
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("calc stdout is not a calculation: %v\n%s", err, out)
	}
	for key, want := range map[string]string{
		"equinox":         "2024-09-22",
		"summer_solstice": "2024-06-20",
		"winter_solstice": "2024-12-21",
		"autumn_equinox":  "2024-09-22",
		"spring_equinox":  "2025-03-20",
	} {
		at, ok := got.Season[key]
		if !ok {
			t.Fatalf("season.%s is missing on an ordinary day", key)
		}
		if date := at.Format("2006-01-02"); date != want {
			t.Fatalf("season.%s = %s, want %s", key, date, want)
		}
	}
	for _, key := range []string{
		"perihelion", "aphelion",
		"cross_quarter_spring", "cross_quarter_summer",
		"cross_quarter_autumn", "cross_quarter_winter",
	} {
		if _, ok := got.Season[key]; !ok {
			t.Fatalf("season.%s is missing on an ordinary day", key)
		}
	}
}

func TestCalcGraphCLI(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_GRAPH_HELPER"
	if os.Getenv(helperEnv) == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-l", "52.5200066:13.404954", "-d", "20240601",
			"-g", "-e", "sun.dawn", "-e", "sun.dusk", "-e", "sun.night",
			"-e", "season.winter_solstice",
		}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcGraphCLI$")
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}

	text := string(out)
	if json.Valid(out) {
		t.Fatalf("calc -g printed JSON instead of a graph:\n%s", text)
	}
	if !strings.Contains(text, "astro event times 2024-06-01") {
		t.Fatalf("graph header missing:\n%s", text)
	}
	for _, want := range []string{"sun.dawn", "sun.dusk", "00:00", "24:00"} {
		if !strings.Contains(text, want) {
			t.Fatalf("graph missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "sun.rise") {
		t.Fatalf("graph ignores the event filter:\n%s", text)
	}
	if !strings.Contains(text, "events not in graph:") {
		t.Fatalf("graph does not label the next-events table:\n%s", text)
	}
	if !strings.Contains(text, "sun.night") {
		t.Fatalf("graph does not report the next sun.night occurrence:\n%s", text)
	}
	if !strings.Contains(text, "season.winter_solstice") {
		t.Fatalf("graph does not show the next requested season event:\n%s", text)
	}
	if strings.Contains(text, "season.equinox") {
		t.Fatalf("graph shows a season event excluded by the filter:\n%s", text)
	}
	if strings.Index(text, "events not in graph:") > strings.Index(text, "sun.dawn") {
		t.Fatalf("next-events table is not above the graph:\n%s", text)
	}
}

func TestValidateCalcRange(t *testing.T) {
	for _, value := range []int{0, 1, 30} {
		if err := validateCalcRange(value); err != nil {
			t.Fatalf("validateCalcRange(%d) error: %v", value, err)
		}
	}
	if err := validateCalcRange(-1); err == nil {
		t.Fatal("validateCalcRange(-1) succeeded, want error")
	}
	if err := validateCalcRange(maxCalcRange); err != nil {
		t.Fatalf("validateCalcRange(maxCalcRange) error: %v", err)
	}
	if err := validateCalcRange(maxCalcRange + 1); err == nil {
		t.Fatal("validateCalcRange accepted a range above the maximum")
	}
}

func TestPprintReturnsMarshalErrors(t *testing.T) {
	if err := pprint(func() {}); err == nil {
		t.Fatal("pprint succeeded for an unmarshalable value")
	}
}

func TestCalcExplicitStdoutLog(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_EXPLICIT_HELPER"
	if value := os.Getenv(helperEnv); value != "" {
		os.Args = []string{
			"astrolaunch", "calc", "--log-level", "debug",
			"--log-file=" + value, "-d", "20241112",
		}
		main()
		os.Exit(0)
	}

	for _, value := range []string{"/dev/stdout", "-", "stdout"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCalcExplicitStdoutLog$")
		cmd.Env = append(os.Environ(), helperEnv+"="+value)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("--log-file=%s helper failed: %v\n%s", value, err, stderr.String())
		}
		text := string(out)
		if !fallbackLogPresent(text) {
			t.Fatalf("--log-file=%s: explicit stdout log missing:\n%s", value, out)
		}
		if !strings.Contains(text, `"time"`) {
			t.Fatalf("--log-file=%s: calc JSON missing from stdout:\n%s", value, out)
		}
		if stderr.Len() != 0 {
			t.Fatalf("--log-file=%s: stderr = %q, want empty", value, stderr.String())
		}
	}
}

func TestLogFileDefault(t *testing.T) {
	var c cliOptions
	if got := c.logFile(); got != defaultLogFile {
		t.Fatalf("logFile() = %q, want %q", got, defaultLogFile)
	}

	explicit := "-"
	c.LogFile = &explicit
	if got := c.logFile(); got != explicit {
		t.Fatalf("logFile() = %q, want %q", got, explicit)
	}
}

func TestParseExecTimeout(t *testing.T) {
	valid := []string{"120s", "2m", "1h", "1d"}
	for _, value := range valid {
		dur, err := parseExecTimeout(value)
		if err != nil {
			t.Fatalf("parseExecTimeout(%q) error: %v", value, err)
		}
		if dur <= 0 {
			t.Fatalf("parseExecTimeout(%q) = %s, want positive duration", value, dur)
		}
	}

	invalid := []string{"", "nope", "0", "-1m"}
	for _, value := range invalid {
		if _, err := parseExecTimeout(value); err == nil {
			t.Fatalf("parseExecTimeout(%q) succeeded, want error", value)
		}
	}
}

func TestCalcTableCLI(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_TABLE_HELPER"
	if os.Getenv(helperEnv) == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-l", "52.5200066:13.404954", "-d", "20240601",
			"-t", "-e", "sun.dawn", "-e", "moon.rise", "-e", "season.winter_solstice",
		}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcTableCLI$")
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}

	text := string(out)
	if json.Valid(out) {
		t.Fatalf("calc -t printed JSON instead of a table:\n%s", text)
	}
	for _, want := range []string{"EVENT", "TIME", "moon.rise", "sun.dawn", "season.winter_solstice"} {
		if !strings.Contains(text, want) {
			t.Fatalf("table missing %q:\n%s", want, text)
		}
	}
	order := []string{"moon.rise", "sun.dawn", "season.winter_solstice"}
	previous := -1
	for _, selector := range order {
		index := strings.Index(text, selector)
		if index < previous {
			t.Fatalf("table is not sorted by occurrence:\n%s", text)
		}
		previous = index
	}
}

func TestCalcSourceFilterCLI(t *testing.T) {
	const helperEnv = "ASTROLAUNCH_CALC_SOURCE_HELPER"
	if os.Getenv(helperEnv) == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-l", "52.5200066:13.404954", "-d", "20240601",
			"-e", "sun",
		}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcSourceFilterCLI$")
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}

	var got calc.Calc
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("calc stdout is not a calculation: %v\n%s", err, out)
	}
	if len(got.Sun) == 0 {
		t.Fatal("sun filter returned no sun events")
	}
	if len(got.Moon) != 0 || len(got.Season) != 0 {
		t.Fatalf("sun filter leaked moon/season events: moon %d/season %d", len(got.Moon), len(got.Season))
	}
}

func TestExecSourceExpansion(t *testing.T) {
	ops, err := execOperations([]string{"true"}, []string{"sun"}, "1m", "2h")
	if err != nil {
		t.Fatalf("execOperations error: %v", err)
	}
	if len(ops) != 1 || len(ops[0].Events) == 0 {
		t.Fatalf("source operation = %+v", ops)
	}
	for _, event := range ops[0].Events {
		if _, _, err := calc.ParseSelector(event); err != nil {
			t.Fatalf("expanded event %q is invalid: %v", event, err)
		}
		if len(event) < 5 || event[:4] != "sun." {
			t.Fatalf("expanded event %q is not a sun event", event)
		}
	}
}
