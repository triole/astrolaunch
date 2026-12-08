package main

import (
	"astrolaunch/src/logger"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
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

func TestListDoesNotExecuteInlineOperations(t *testing.T) {
	if os.Getenv("ASTROLAUNCH_LIST_HELPER") == "1" {
		os.Args = []string{
			"astrolaunch", "list", "-c", os.Getenv("ASTROLAUNCH_LIST_CONF"),
		}
		main()
		os.Exit(0)
	}

	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	confPath := filepath.Join(dir, "conf.yaml")
	conf := fmt.Sprintf(`operations:
  - name: inline
    at: sun.solar_noon
    range:
      pre: 48h
      post: 48h
    exec:
      - ["sh", "-c", "printf x > %s"]
`, marker)
	if err := os.WriteFile(confPath, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestListDoesNotExecuteInlineOperations$")
	cmd.Env = append(os.Environ(),
		"ASTROLAUNCH_LIST_HELPER=1",
		"ASTROLAUNCH_LIST_CONF="+confPath,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("list helper failed: %v\n%s", err, stderr.String())
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("list executed an inline operation:\n%s", out)
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat marker: %v", err)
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
	if !strings.Contains(stderr.String(), "no location configured") {
		t.Fatalf("fallback log was not written to stderr: %q", stderr.String())
	}
}

func TestCalcStdoutIsJSONWithoutLocation(t *testing.T) {
	if os.Getenv("ASTROLAUNCH_CALC_HELPER") == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-c", os.Getenv("ASTROLAUNCH_CALC_CONF"),
			"-t", "nope", "-d", "20241112",
		}
		main()
		os.Exit(0)
	}

	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(confPath, []byte("operations_dir: \"\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcStdoutIsJSONWithoutLocation$")
	cmd.Env = append(os.Environ(),
		"ASTROLAUNCH_CALC_HELPER=1",
		"ASTROLAUNCH_CALC_CONF="+confPath,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}
	if !json.Valid(out) {
		t.Fatalf("calc stdout is not valid JSON:\n%s", out)
	}
	if !strings.Contains(stderr.String(), "no location configured") {
		t.Fatalf("fallback log was not written to stderr: %q", stderr.String())
	}
}

func TestGetUserdataMapFallsBackOnLookupFailure(t *testing.T) {
	old := currentUser
	currentUser = func() (*user.User, error) { return nil, errors.New("no user") }
	t.Cleanup(func() { currentUser = old })
	t.Setenv("HOME", "/tmp/test-home")

	m := getUserdataMap()
	if m["home"] != "/tmp/test-home/" {
		t.Fatalf("home = %q, want environment fallback", m["home"])
	}
	if _, ok := m["user_id"]; ok {
		t.Fatal("fallback unexpectedly contains a user id")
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
}

func TestPprintReturnsMarshalErrors(t *testing.T) {
	if err := pprint(func() {}); err == nil {
		t.Fatal("pprint succeeded for an unmarshalable value")
	}
}

func TestCalcExplicitStdoutLog(t *testing.T) {
	if os.Getenv("ASTROLAUNCH_CALC_EXPLICIT_HELPER") == "1" {
		os.Args = []string{
			"astrolaunch", "calc", "-c", os.Getenv("ASTROLAUNCH_CALC_EXPLICIT_CONF"),
			"--log-file=/dev/stdout", "-d", "20241112",
		}
		main()
		os.Exit(0)
	}

	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	if err := os.WriteFile(confPath, []byte("operations_dir: \"\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestCalcExplicitStdoutLog$")
	cmd.Env = append(os.Environ(),
		"ASTROLAUNCH_CALC_EXPLICIT_HELPER=1",
		"ASTROLAUNCH_CALC_EXPLICIT_CONF="+confPath,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("calc helper failed: %v\n%s", err, stderr.String())
	}
	text := string(out)
	if !strings.Contains(text, "no location configured") {
		t.Fatalf("explicit stdout log missing:\n%s", out)
	}
	if !strings.Contains(text, `"time"`) {
		t.Fatalf("calc JSON missing from stdout:\n%s", out)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestHasLogFileFlag(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{args: []string{"calc"}, want: false},
		{args: []string{"calc", "--log-file", "stdout"}, want: true},
		{args: []string{"calc", "--log-file=/dev/stdout"}, want: true},
		{args: []string{"exec", "--cmd", "--log-file"}, want: false},
		{args: []string{"exec", "--cmd=--log-file"}, want: false},
	}
	for _, tc := range tests {
		if got := hasLogFileFlag(tc.args); got != tc.want {
			t.Fatalf("hasLogFileFlag(%q) = %v, want %v", tc.args, got, tc.want)
		}
	}
}
