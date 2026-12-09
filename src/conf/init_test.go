package conf

import "testing"

func TestInitCreatesInMemoryConfig(t *testing.T) {
	c := Init(true)
	if !c.DryRun {
		t.Fatal("DryRun = false, want true")
	}
	if c.Now.Local.IsZero() || c.Now.UTC.IsZero() {
		t.Fatal("Init did not set the current time")
	}
}
