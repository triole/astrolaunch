package conf

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestReadConfDoesNotRequireOpsDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	writeTestFile(t, path, "location:\n  lat: 51.5\n  lon: -0.1\n")

	lg, _ := newTestLogger(t)
	c := Init(path, false, lg)
	c.ReadConf()

	if c.Content.Location.Lat != 51.5 || c.Content.Location.Lon != -0.1 {
		t.Fatalf("location = %+v, want 51.5/-0.1", c.Content.Location)
	}
}

func TestReadConfDoesNotValidateInlineOperations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	writeTestFile(t, path, `location:
  lat: 51.5
  lon: -0.1
operations:
  - name: broken
    at: sun.dawn
    exec: []
`)

	lg, _ := newTestLogger(t)
	c := Init(path, false, lg)
	c.ReadConf()

	if len(c.Content.Operations) != 1 {
		t.Fatalf("got %d inline operations, want 1", len(c.Content.Operations))
	}
}

func TestReadOpsAppliesFileDefaults(t *testing.T) {
	dir := t.TempDir()
	opsDir := filepath.Join(dir, "ops")
	if err := os.Mkdir(opsDir, 0700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(opsDir, "op.yaml"), `name: op
at: sun.dawn
exec:
  - ["date"]
`)
	path := filepath.Join(dir, "conf.yaml")
	writeTestFile(t, path, `operations_dir: "`+filepath.ToSlash(opsDir)+`"
default_range:
  pre: 1m
  post: 2h
`)

	lg, _ := newTestLogger(t)
	c := Init(path, false, lg)
	c.ReadConf()
	c.ReadOps()

	if len(c.Content.Operations) != 1 {
		t.Fatalf("got %d operations, want 1", len(c.Content.Operations))
	}
	op := c.Content.Operations[0]
	if op.Range.Pre != "1m" || op.Range.Post != "2h" {
		t.Fatalf("range = %+v, want 1m/2h", op.Range)
	}
}

func TestReadOpsAppliesDefaultsToInlineOperationsWithoutOpsDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "conf.yaml")
	writeTestFile(t, path, `default_range:
  pre: 1m
  post: 2h
operations:
  - name: inline
    at: sun.dawn
    exec:
      - ["date"]
`)

	lg, _ := newTestLogger(t)
	c := Init(path, false, lg)
	c.ReadConf()
	c.ReadOps()

	if len(c.Content.Operations) != 1 {
		t.Fatalf("got %d operations, want 1", len(c.Content.Operations))
	}
	op := c.Content.Operations[0]
	if op.Range.Pre != "1m" || op.Range.Post != "2h" {
		t.Fatalf("range = %+v, want 1m/2h", op.Range)
	}
}

func TestOpsFilterRegexp(t *testing.T) {
	for _, filter := range []string{"", ".*", "test"} {
		rx, err := opsFilterRegexp(filter)
		if err != nil {
			t.Fatalf("opsFilterRegexp(%q) error: %v", filter, err)
		}
		if rx == "" {
			t.Fatalf("opsFilterRegexp(%q) returned an empty regexp", filter)
		}
	}

	if _, err := opsFilterRegexp("["); err == nil {
		t.Fatal("opsFilterRegexp(\"[\") succeeded, want error")
	}
}

func TestDecodeYAMLRejectsUnknownFields(t *testing.T) {
	var c ConfContent
	if err := decodeYAML([]byte("bogus: true\n"), &c); err == nil {
		t.Fatal("decodeYAML accepted an unknown field")
	}
}
