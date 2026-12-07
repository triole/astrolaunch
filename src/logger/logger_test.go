package logger

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLevelFiltering(t *testing.T) {
	tests := []struct {
		level string
		want  map[string]bool
	}{
		{
			level: "trace",
			want:  map[string]bool{"trace": true, "debug": true, "info": true, "warn": true, "error": true},
		},
		{
			level: "debug",
			want:  map[string]bool{"trace": false, "debug": true, "info": true, "warn": true, "error": true},
		},
		{
			level: "info",
			want:  map[string]bool{"trace": false, "debug": false, "info": true, "warn": true, "error": true},
		},
		{
			level: "warn",
			want:  map[string]bool{"trace": false, "debug": false, "info": false, "warn": true, "error": true},
		},
		{
			level: "error",
			want:  map[string]bool{"trace": false, "debug": false, "info": false, "warn": false, "error": true},
		},
		{
			level: "fatal",
			want:  map[string]bool{"trace": false, "debug": false, "info": false, "warn": false, "error": false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.level, func(t *testing.T) {
			var buf strings.Builder
			lg, err := NewLogger(tc.level, "", false, "auto")
			if err != nil {
				t.Fatalf("NewLogger: %v", err)
			}
			lg.SetOutput(&buf)
			t.Cleanup(func() { _ = lg.Close() })

			lg.Trace("msg-trace", nil)
			lg.Debug("msg-debug", nil)
			lg.Info("msg-info", nil)
			lg.Warn("msg-warn", nil)
			lg.Error("msg-error", nil)

			got := buf.String()
			for name, want := range tc.want {
				found := strings.Contains(got, "msg-"+name)
				if found != want {
					t.Fatalf("level %s: message %q emitted=%v, want %v\noutput:\n%s",
						tc.level, name, found, want, got)
				}
			}
			// Fatal exits the process, so assert its filter through shows.
			if !lg.shows(FatalLevel) {
				t.Fatalf("level %s: fatal messages must always be enabled", tc.level)
			}
		})
	}
}

func TestUnknownLevelIsRejected(t *testing.T) {
	lg, err := NewLogger("nonsense", "", false, "auto")
	if err == nil {
		t.Fatalf("NewLogger accepted an unknown level: %v", lg)
	}
	if lg != nil {
		t.Fatalf("NewLogger returned a logger with an unknown level: %v", lg)
	}
	if !strings.Contains(err.Error(), "nonsense") {
		t.Fatalf("error %q does not name the level", err)
	}
}

func TestEmptyLevelDefaultsToInfo(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("", "", false, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Debug("msg-debug", nil)
	lg.Info("msg-info", nil)
	lg.Warn("msg-warn", nil)

	got := buf.String()
	if strings.Contains(got, "msg-debug") {
		t.Fatalf("debug message emitted at the default level: %q", got)
	}
	if !strings.Contains(got, "msg-info") || !strings.Contains(got, "msg-warn") {
		t.Fatalf("default level is not info: %q", got)
	}
}

func TestNewLoggerOpensFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plg.log")
	lg, err := NewLogger("info", path, false, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.Info("hello", map[string]interface{}{"target": "10.0.0.1"})
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	got := string(content)
	if !strings.Contains(got, "hello") || !strings.Contains(got, "target=10.0.0.1") {
		t.Fatalf("log file content = %q", got)
	}
	if strings.Contains(got, "\033[") {
		t.Fatalf("file output contains ANSI escapes: %q", got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Fatalf("log file permissions = %04o, want no group/other access", perm)
		}
	}
}

func TestNewLoggerRejectsUnopenableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "plg.log")

	lg, err := NewLogger("info", path, false, "auto")
	if err == nil {
		t.Fatal("expected an error for a log file in a missing directory")
	}
	if lg != nil {
		t.Fatalf("NewLogger returned a logger despite the error: %v", lg)
	}
	if !strings.Contains(err.Error(), "open log file") {
		t.Fatalf("error = %v, want an open log file message", err)
	}
}

func TestFormatFieldsSorted(t *testing.T) {
	lg := &Logger{colors: false}
	got := lg.formatFields(map[string]interface{}{"zeta": 1, "alpha": "x", "mid": true})
	want := "alpha=x mid=true zeta=1"
	if got != want {
		t.Fatalf("formatFields = %q, want %q", got, want)
	}
	if got := lg.formatFields(nil); got != "" {
		t.Fatalf("formatFields(nil) = %q, want empty", got)
	}
}

func TestFormatFieldsColored(t *testing.T) {
	lg := &Logger{colors: true}
	got := lg.formatFields(map[string]interface{}{"alpha": "x", "zeta": 1, "mid": true})
	for _, want := range []string{
		ansiDim + "alpha=" + ansiReset + ansiGreen + "x" + ansiReset,
		ansiDim + "mid=" + ansiReset + ansiMagenta + "true" + ansiReset,
		ansiDim + "zeta=" + ansiReset + ansiYellow + "1" + ansiReset,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("formatFields = %q, want it to contain %q", got, want)
		}
	}
}

func TestColorPrefix(t *testing.T) {
	plain := &Logger{colors: false}
	if got := plain.colorPrefix("INFO"); got != "INFO" {
		t.Fatalf("colors off: colorPrefix = %q, want INFO", got)
	}

	colored := &Logger{colors: true}
	if got := colored.colorPrefix("WARN"); !strings.Contains(got, "\033[33m") || !strings.Contains(got, "WARN") {
		t.Fatalf("colorPrefix = %q, want the yellow WARN prefix", got)
	}
	if got := colored.colorPrefix("CUSTOM"); got != "[CUSTOM]" {
		t.Fatalf("unknown level: colorPrefix = %q, want [CUSTOM]", got)
	}
}

func TestNewLoggerStreamsNeedNoFile(t *testing.T) {
	for _, name := range []string{"", "-", "stdout", "/dev/stdout"} {
		lg, err := NewLogger("info", name, false, "auto")
		if err != nil {
			t.Fatalf("NewLogger(%q): %v", name, err)
		}
		if lg.file != nil || lg.out != os.Stdout {
			t.Fatalf("NewLogger(%q) did not use stdout: file=%v", name, lg.file)
		}
	}

	for _, name := range []string{"stderr", "/dev/stderr"} {
		lg, err := NewLogger("info", name, false, "auto")
		if err != nil {
			t.Fatalf("NewLogger(%q): %v", name, err)
		}
		if lg.file != nil || lg.out != os.Stderr {
			t.Fatalf("NewLogger(%q) did not use stderr: file=%v", name, lg.file)
		}
	}
}

func TestJSONOutput(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("hello", map[string]interface{}{
		"alpha": "x",
		"zeta":  1,
		"err":   errors.New("boom"),
		"when":  time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		"dur":   90 * time.Minute,
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["level"] != "info" || entry["msg"] != "hello" {
		t.Fatalf("unexpected level/msg: %#v", entry)
	}
	if entry["alpha"] != "x" || entry["zeta"] != float64(1) || entry["err"] != "boom" {
		t.Fatalf("unexpected fields: %#v", entry)
	}
	if entry["when"] != "2024-01-02T03:04:05Z" {
		t.Fatalf("unexpected time value: %#v", entry["when"])
	}
	if entry["dur"] != "1h30m0s" {
		t.Fatalf("unexpected duration value: %#v", entry["dur"])
	}
	if _, ok := entry["time"].(string); !ok {
		t.Fatalf("time is not a string: %#v", entry["time"])
	}
}

func TestJSONOutputFallsBackForUnsupportedValue(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("weird", map[string]interface{}{"ch": make(chan int), "ok": "yes"})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["msg"] != "weird" || entry["ch"] == nil || entry["ok"] != "yes" {
		t.Fatalf("unexpected entry: %#v", entry)
	}
}

type loggingStringer struct{ lg *Logger }

func (s loggingStringer) String() string {
	s.lg.Info("nested", nil)
	return "value"
}

func TestStringerLoggingDoesNotDeadlock(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", false, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	done := make(chan struct{})
	go func() {
		lg.Info("outer", map[string]interface{}{"value": loggingStringer{lg}})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock while formatting a Stringer that logs")
	}

	out := buf.String()
	if !strings.Contains(out, `"msg":"nested"`) && !strings.Contains(out, "nested") {
		t.Fatalf("nested log missing: %q", out)
	}
	if !strings.Contains(out, "outer") {
		t.Fatalf("outer log missing: %q", out)
	}
}

type loggingMarshaler struct{ lg *Logger }

func (m loggingMarshaler) MarshalJSON() ([]byte, error) {
	m.lg.Info("nested", nil)
	return []byte(`"value"`), nil
}

func TestMarshalerLoggingDoesNotDeadlock(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)

	done := make(chan struct{})
	go func() {
		lg.Info("outer", map[string]interface{}{"value": loggingMarshaler{lg}})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock while marshaling a value that logs")
	}

	out := buf.String()
	if !strings.Contains(out, `"msg":"nested"`) {
		t.Fatalf("nested log missing: %q", out)
	}
	if !strings.Contains(out, `"msg":"outer"`) {
		t.Fatalf("outer log missing: %q", out)
	}
}

func TestColorsEnabled(t *testing.T) {
	t.Setenv("NO_COLOR", "")

	if !colorsEnabled("auto", true) {
		t.Fatal("auto colors should be enabled on a terminal")
	}
	if colorsEnabled("auto", false) {
		t.Fatal("auto colors should be disabled for non-terminals")
	}
	if !colorsEnabled("always", false) {
		t.Fatal("always should force colors on non-terminals")
	}
	if colorsEnabled("never", true) {
		t.Fatal("never should disable colors")
	}

	t.Setenv("NO_COLOR", "1")
	if colorsEnabled("auto", true) {
		t.Fatal("NO_COLOR should disable auto colors")
	}
	if !colorsEnabled("always", true) {
		t.Fatal("always should override NO_COLOR")
	}
	if colorsEnabled("never", true) {
		t.Fatal("never should disable colors")
	}
}

func TestIsTerminal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Fatal("regular file reported as terminal")
	}

	var buf strings.Builder
	if isTerminal(&buf) {
		t.Fatal("strings.Builder reported as terminal")
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if isTerminal(r) {
		t.Fatal("pipe reported as terminal")
	}

	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "freebsd" {
		null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer null.Close()
		if isTerminal(null) {
			t.Fatal("/dev/null reported as terminal")
		}
	}
}

type countingMarshaler struct{ calls *int }

func (c countingMarshaler) MarshalJSON() ([]byte, error) {
	(*c.calls)++
	return []byte(`"ok"`), nil
}

func TestJSONMarshalerRunsOnce(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	calls := 0
	lg.Info("once", map[string]interface{}{"v": countingMarshaler{calls: &calls}})
	if calls != 1 {
		t.Fatalf("MarshalJSON called %d times, want 1", calls)
	}

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["v"] != "ok" {
		t.Fatalf("unexpected value: %#v", entry["v"])
	}
}

func TestTextEscapesControlCharacters(t *testing.T) {
	lg := &Logger{colors: false}
	got := lg.formatFields(map[string]interface{}{
		"key\n": "value\r\x1b[31mred",
		"err":   errors.New("boom\nfake"),
		"nul":   "a\tb\x00c\u009b",
	})
	if strings.ContainsAny(got, "\n\r\x1b\x00\t") || strings.ContainsRune(got, '\u009b') {
		t.Fatalf("text output contains control characters: %q", got)
	}
	for _, want := range []string{`key\n=`, `value\r\x1b[31mred`, `boom\nfake`, `a\tb\x00c\x9b`} {
		if !strings.Contains(got, want) {
			t.Fatalf("text output %q does not contain %q", got, want)
		}
	}
}

func TestTextMessageEscaped(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", false, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	lg.Info("real\nINFO fake\x1b[31m", nil)

	out := buf.String()
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("message injected a newline: %q", out)
	}
	if !strings.Contains(out, `real\nINFO fake\x1b[31m`) {
		t.Fatalf("message was not escaped: %q", out)
	}
}

func TestTimeFieldUsesRFC3339Nano(t *testing.T) {
	lg := &Logger{colors: false}
	ts := time.Date(2024, 1, 2, 3, 4, 5, 123456789, time.UTC)
	got := lg.formatFields(map[string]interface{}{"at": ts})
	if !strings.Contains(got, "2024-01-02T03:04:05.123456789Z") {
		t.Fatalf("time field lost precision: %q", got)
	}
}

func TestJSONReservedFieldNames(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "auto")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("hello", map[string]interface{}{
		"time":       "caller-time",
		"level":      "caller-level",
		"msg":        "caller-msg",
		"field_time": "existing",
	})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["time"] == "caller-time" || entry["level"] != "info" || entry["msg"] != "hello" {
		t.Fatalf("reserved fields overwritten: %#v", entry)
	}
	if entry["field_time"] != "existing" {
		t.Fatalf("existing field_time lost: %#v", entry["field_time"])
	}
	if entry["field_field_time"] != "caller-time" {
		t.Fatalf("colliding time field lost: %#v", entry["field_field_time"])
	}
	if entry["field_level"] != "caller-level" || entry["field_msg"] != "caller-msg" {
		t.Fatalf("colliding level/msg fields lost: %#v", entry)
	}
}

func TestColorModeAlwaysFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "color.log")
	lg, err := NewLogger("info", path, false, "always")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.Info("hello", nil)
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(content), "\033[") {
		t.Fatalf("always mode did not emit colors: %q", content)
	}
}

func TestColorModeNever(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	lg.Info("hello", nil)
	if strings.Contains(buf.String(), "\033[") {
		t.Fatalf("never mode emitted colors: %q", buf.String())
	}
}

func TestWriteAfterCloseIgnored(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	lg.Info("before", nil)
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	lg.Info("after", nil)

	out := buf.String()
	if !strings.Contains(out, "before") {
		t.Fatalf("pre-close message missing: %q", out)
	}
	if strings.Contains(out, "after") {
		t.Fatalf("post-close message was written: %q", out)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	lg, err := NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := lg.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestCloseReportsFileError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "error.log")
	lg, err := NewLogger("info", path, false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.Info("hello", nil)
	if err := lg.file.Close(); err != nil {
		t.Fatalf("external close: %v", err)
	}
	if err := lg.Close(); err == nil {
		t.Fatal("expected Close to report the already-closed file")
	}
}

func TestChildOutputAvoidsLogStream(t *testing.T) {
	tests := []struct {
		name    string
		json    bool
		logFile string
		want    *os.File
	}{
		{name: "text keeps stdout", json: false, logFile: "", want: os.Stdout},
		{name: "json moves child off stdout", json: true, logFile: "", want: os.Stderr},
		{name: "json to stderr moves child to stdout", json: true, logFile: "stderr", want: os.Stdout},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lg, err := NewLogger("info", tc.logFile, tc.json, "never")
			if err != nil {
				t.Fatalf("NewLogger: %v", err)
			}
			t.Cleanup(func() { _ = lg.Close() })
			if got := lg.ChildOutput(); got != tc.want {
				t.Fatalf("ChildOutput() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestChildOutputKeepsStdoutWhenLoggingToFile(t *testing.T) {
	lg, err := NewLogger("info", filepath.Join(t.TempDir(), "log.json"), true, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	t.Cleanup(func() { _ = lg.Close() })
	if got := lg.ChildOutput(); got != os.Stdout {
		t.Fatalf("ChildOutput() = %v, want stdout for a file log", got)
	}
}

type invalidJSONValue struct{}

func (invalidJSONValue) MarshalJSON() ([]byte, error) { return []byte("{"), nil }

func TestJSONOutputAlwaysValid(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("unsupported", map[string]interface{}{
		"chan":         make(chan int),
		"func":         func() {},
		"nan":          math.NaN(),
		"complex":      complex(1, 2),
		"int_keys":     map[int]string{1: "one"},
		"invalid_utf8": string([]byte{0xff, 0xfe}),
		"bad_json":     invalidJSONValue{},
	})

	line := strings.TrimSpace(buf.String())
	if !json.Valid([]byte(line)) {
		t.Fatalf("invalid JSON: %s", line)
	}
	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("unmarshal: %v\noutput: %s", err, line)
	}
	for _, key := range []string{
		"chan", "func", "nan", "complex", "int_keys", "invalid_utf8", "bad_json",
		"time", "level", "msg",
	} {
		if _, ok := entry[key]; !ok {
			t.Fatalf("field %q missing: %s", key, line)
		}
	}
}

func TestMaxBytesRotatesLogFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	lg, err := NewLogger("info", path, false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetMaxBytes(1) // rotate on every record
	lg.Info("first", nil)
	lg.Info("second", nil)
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read current log: %v", err)
	}
	backup, err := os.ReadFile(path + ".1")
	if err != nil {
		t.Fatalf("read rotated log: %v", err)
	}
	if !strings.Contains(string(current), "second") {
		t.Fatalf("current log = %q, want the last record", current)
	}
	if strings.Contains(string(current), "first") {
		t.Fatalf("current log still holds the rotated record: %q", current)
	}
	if !strings.Contains(string(backup), "first") {
		t.Fatalf("rotated log = %q, want the first record", backup)
	}
}

func TestMaxBytesDisabledByDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	lg, err := NewLogger("info", path, false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.Info("one", nil)
	lg.Info("two", nil)
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if _, err := os.Stat(path + ".1"); !os.IsNotExist(err) {
		t.Fatalf("log rotated without a size cap: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(data), "one") || !strings.Contains(string(data), "two") {
		t.Fatalf("log = %q, want both records", data)
	}
}

func TestMaxBytesIgnoredForStreams(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "-", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	lg.SetMaxBytes(1)
	lg.Info("hello", nil)
	if err := lg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !strings.Contains(buf.String(), "hello") {
		t.Fatalf("record missing: %q", buf.String())
	}
}

type blockingStringer struct {
	started chan struct{}
	release chan struct{}
}

func (s blockingStringer) String() string {
	close(s.started)
	<-s.release
	return "slow"
}

func TestTimestampsFollowWriteOrder(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		lg.Info("first", map[string]interface{}{
			"v": blockingStringer{started: started, release: release},
		})
	}()
	<-started
	// The text timestamp has millisecond precision; span a few so a
	// timestamp captured before rendering is detectably earlier.
	time.Sleep(10 * time.Millisecond)
	lg.Info("second", nil)
	close(release)
	<-done

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d records: %q", len(lines), buf.String())
	}
	if !strings.Contains(lines[0], "second") {
		t.Fatalf("write order changed: %q", buf.String())
	}
	if later := recordTime(t, lines[1]); later.Before(recordTime(t, lines[0])) {
		t.Fatalf("timestamps out of order:\n%s", buf.String())
	}
}

func recordTime(t *testing.T, line string) time.Time {
	t.Helper()
	start := strings.Index(line, "[")
	end := strings.Index(line, "]")
	if start < 0 || end <= start {
		t.Fatalf("no timestamp in %q", line)
	}
	ts, err := time.ParseInLocation(
		"2006-01-02 15:04:05.000 MST", line[start+1:end], time.Local,
	)
	if err != nil {
		t.Fatalf("parse timestamp %q: %v", line[start+1:end], err)
	}
	return ts
}

func TestSyncCloseSkipsNonRegularFiles(t *testing.T) {
	if err := syncClose(nil); err != nil {
		t.Fatalf("syncClose(nil) = %v, want nil", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := syncClose(w); err != nil {
		t.Fatalf("syncClose(pipe) = %v, want nil", err)
	}
}

type sequenceWriter struct {
	errs []error
	n    int
}

func (w *sequenceWriter) Write([]byte) (int, error) {
	err := w.errs[w.n%len(w.errs)]
	w.n++
	return 0, err
}

func TestCloseReportsWriteError(t *testing.T) {
	first := errors.New("first write failed")
	second := errors.New("second write failed")
	lg, err := NewLogger("info", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	w := &sequenceWriter{errs: []error{first, second}}
	lg.SetOutput(w)

	lg.Info("one", nil)
	lg.Info("two", nil)

	err = lg.Close()
	if !errors.Is(err, first) {
		t.Fatalf("Close = %v, want the first write error", err)
	}
	if errors.Is(err, second) {
		t.Fatalf("Close reported the later write error: %v", err)
	}
	if w.n != 2 {
		t.Fatalf("writer called %d times, want 2", w.n)
	}
}
