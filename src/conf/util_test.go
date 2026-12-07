package conf

import (
	"astrolaunch/src/logger"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestLogger(t *testing.T) (*logger.Logger, *strings.Builder) {
	t.Helper()
	lg, err := logger.NewLogger("trace", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	var buf strings.Builder
	lg.SetOutput(&buf)
	t.Cleanup(func() { _ = lg.Close() })
	return lg, &buf
}

func TestFindMissingFolderReturnsErrorWithoutLogging(t *testing.T) {
	lg, buf := newTestLogger(t)
	c := Conf{Lg: lg}
	dir := filepath.Join(t.TempDir(), "missing")

	files, err := c.find(dir, `.*\.ya?ml$`)
	if err == nil {
		t.Fatal("find returned no error for a missing folder")
	}
	if len(files) != 0 {
		t.Fatalf("find returned files %v for a missing folder", files)
	}
	if !strings.Contains(err.Error(), dir) {
		t.Fatalf("error %q does not name the folder", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("find logged %q, want the caller to report the error once", buf.String())
	}
}

func TestFindReturnsMatchingFiles(t *testing.T) {
	lg, _ := newTestLogger(t)
	c := Conf{Lg: lg}
	dir := t.TempDir()
	op := filepath.Join(dir, "op.yaml")
	if err := os.WriteFile(op, []byte("name: op\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	files, err := c.find(dir, `.*\.ya?ml$`)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if len(files) != 1 || files[0] != op {
		t.Fatalf("find = %v, want [%s]", files, op)
	}
}
