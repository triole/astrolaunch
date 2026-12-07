package logger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
			want:  map[string]bool{"debug": true, "info": true, "warn": true, "error": true},
		},
		{
			level: "debug",
			want:  map[string]bool{"debug": true, "info": true, "warn": true, "error": true},
		},
		{
			level: "info",
			want:  map[string]bool{"debug": false, "info": true, "warn": false, "error": true},
		},
		{
			level: "warn",
			want:  map[string]bool{"debug": false, "info": false, "warn": true, "error": true},
		},
		{
			level: "error",
			want:  map[string]bool{"debug": false, "info": false, "warn": false, "error": true},
		},
	}

	for _, tc := range tests {
		t.Run(tc.level, func(t *testing.T) {
			var buf strings.Builder
			lg, err := NewLogger(tc.level, "", false)
			if err != nil {
				t.Fatalf("NewLogger: %v", err)
			}
			lg.SetOutput(&buf)
			t.Cleanup(func() { _ = lg.Close() })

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
		})
	}
}

func TestUnknownLevelFallsBackToInfo(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("nonsense", "", false)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("msg-info", nil)
	lg.Warn("msg-warn", nil)

	got := buf.String()
	if !strings.Contains(got, "msg-info") {
		t.Fatalf("info message missing: %q", got)
	}
	if strings.Contains(got, "msg-warn") {
		t.Fatalf("warn message must be filtered at info: %q", got)
	}
}

func TestNewLoggerOpensFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plg.log")
	lg, err := NewLogger("info", path, false)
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
}

func TestNewLoggerRejectsUnopenableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "plg.log")

	lg, err := NewLogger("info", path, false)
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
	for _, name := range []string{"", "stdout", "/dev/stdout"} {
		lg, err := NewLogger("info", name, false)
		if err != nil {
			t.Fatalf("NewLogger(%q): %v", name, err)
		}
		if lg.file != nil || lg.out != os.Stdout {
			t.Fatalf("NewLogger(%q) did not use stdout: file=%v", name, lg.file)
		}
	}

	for _, name := range []string{"stderr", "/dev/stderr"} {
		lg, err := NewLogger("info", name, false)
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
	lg, err := NewLogger("info", "", true)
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
	if _, ok := entry["time"].(string); !ok {
		t.Fatalf("time is not a string: %#v", entry["time"])
	}
}

func TestJSONOutputFallsBackForUnsupportedValue(t *testing.T) {
	var buf strings.Builder
	lg, err := NewLogger("info", "", true)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })

	lg.Info("weird", map[string]interface{}{"ch": make(chan int)})

	var entry map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if entry["msg"] != "weird" || entry["ch"] == nil {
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
	lg, err := NewLogger("info", "", false)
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
	lg, err := NewLogger("info", "", true)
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

	if !colorsEnabled(true) {
		t.Fatal("colors should be enabled on a terminal")
	}
	if colorsEnabled(false) {
		t.Fatal("colors should be disabled for non-terminals")
	}

	t.Setenv("NO_COLOR", "1")
	if colorsEnabled(true) {
		t.Fatal("NO_COLOR should disable colors")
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
}
