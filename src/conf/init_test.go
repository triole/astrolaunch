package conf

import (
	"astrolaunch/src/logger"
	"testing"
)

func TestInitCreatesInMemoryConfig(t *testing.T) {
	lg, err := logger.NewLogger("fatal", "", false, "never")
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	t.Cleanup(func() { _ = lg.Close() })
	c := Init(true, lg)
	if !c.DryRun {
		t.Fatal("DryRun = false, want true")
	}
	if c.Lg != lg {
		t.Fatal("logger was not retained")
	}
	if c.Now.Local.IsZero() || c.Now.UTC.IsZero() {
		t.Fatal("Init did not set the current time")
	}
}
