package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
			lg, err := NewLogger(tc.level, "", true)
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
	lg, err := NewLogger("nonsense", "", true)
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
	lg, err := NewLogger("info", path, true)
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
	if got := string(content); !strings.Contains(got, "hello") || !strings.Contains(got, "target=10.0.0.1") {
		t.Fatalf("log file content = %q", got)
	}
}

func TestNewLoggerRejectsUnopenableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "plg.log")

	lg, err := NewLogger("info", path, true)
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
	got := formatFields(map[string]interface{}{"zeta": 1, "alpha": "x", "mid": true})
	want := "alpha=x mid=true zeta=1"
	if got != want {
		t.Fatalf("formatFields = %q, want %q", got, want)
	}
	if got := formatFields(nil); got != "" {
		t.Fatalf("formatFields(nil) = %q, want empty", got)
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
		lg, err := NewLogger("info", name, true)
		if err != nil {
			t.Fatalf("NewLogger(%q): %v", name, err)
		}
		if lg.file != nil || lg.out != os.Stdout {
			t.Fatalf("NewLogger(%q) did not use stdout: file=%v", name, lg.file)
		}
	}

	for _, name := range []string{"stderr", "/dev/stderr"} {
		lg, err := NewLogger("info", name, true)
		if err != nil {
			t.Fatalf("NewLogger(%q): %v", name, err)
		}
		if lg.file != nil || lg.out != os.Stderr {
			t.Fatalf("NewLogger(%q) did not use stderr: file=%v", name, lg.file)
		}
	}
}
