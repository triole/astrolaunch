package main

import (
	"astrolaunch/src/logger"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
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
