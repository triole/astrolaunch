package conf

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"astrolaunch/src/calc"
)

// The sample operation files live in the repository testdata directory. They are
// JSON documents, which is also valid YAML, so they can be checked strictly with
// the standard library alongside any YAML tooling. Astrolaunch reads no
// configuration files itself, so these tests pin the schema those files must
// describe: they decode into Operation and pass the checks the runtime applies
// to astro selectors and ranges.

// exampleConfig is the expected content of one sample operation file.
type exampleConfig struct {
	file  string
	event string
	exec  []string
	pre   time.Duration
	post  time.Duration
}

var exampleConfigs = []exampleConfig{
	{
		file:  "sunrise.yaml",
		event: "sun.rise",
		exec:  []string{"echo", "good morning"},
		pre:   2 * time.Minute,
		post:  time.Hour,
	},
	{
		file:  "sunset.yaml",
		event: "sun.set",
		exec:  []string{"echo", "sleep tight"},
		pre:   2 * time.Minute,
		post:  time.Hour,
	},
}

// exampleConfigDir returns the testdata directory, independent of the working
// directory a test binary was started in.
func exampleConfigDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata")
}

// decodeOperation decodes an operation config the way a loader has to: strictly,
// so a mistyped key fails instead of being dropped silently, and completely, so a
// second document is not ignored.
func decodeOperation(data []byte) (Operation, error) {
	var op Operation
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&op); err != nil {
		return Operation{}, err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Operation{}, errors.New("file contains more than one document")
	}
	return op, nil
}

// validateOperation applies the checks the runtime performs on an operation: it
// must name an event that resolves and ranges that parse.
func validateOperation(op Operation) error {
	if len(op.Events) == 0 {
		return errors.New("operation defines no event")
	}
	for _, event := range op.Events {
		if _, _, err := calc.ParseSelector(event); err != nil {
			return err
		}
	}
	if err := ValidateRange("pre", op.Range.Pre); err != nil {
		return err
	}
	return ValidateRange("post", op.Range.Post)
}

// TestExampleConfigsAreValid is the regression guard for the sample configs:
// both must decode without unknown keys and describe a runnable operation.
func TestExampleConfigsAreValid(t *testing.T) {
	dir := exampleConfigDir(t)
	for _, want := range exampleConfigs {
		t.Run(want.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, want.file))
			if err != nil {
				t.Fatalf("read config: %v", err)
			}
			op, err := decodeOperation(data)
			if err != nil {
				t.Fatalf("decode config: %v", err)
			}
			if err := validateOperation(op); err != nil {
				t.Fatalf("validate config: %v", err)
			}

			if op.Name == "" {
				t.Fatal("config has no name")
			}
			if !slices.Equal(op.Events, []string{want.event}) {
				t.Fatalf("events = %v, want [%s]", op.Events, want.event)
			}
			if len(op.Exec) != 1 || !slices.Equal(op.Exec[0], want.exec) {
				t.Fatalf("exec = %v, want [%v]", op.Exec, want.exec)
			}
			pre, err := ParseRange("pre", op.Range.Pre)
			if err != nil {
				t.Fatalf("parse pre: %v", err)
			}
			if pre != want.pre {
				t.Fatalf("pre = %s, want %s", pre, want.pre)
			}
			post, err := ParseRange("post", op.Range.Post)
			if err != nil {
				t.Fatalf("parse post: %v", err)
			}
			if post != want.post {
				t.Fatalf("post = %s, want %s", post, want.post)
			}
		})
	}
}

// TestEveryExampleConfigIsCovered fails when a sample config is added without an
// expectation, or an expectation refers to a file that no longer exists.
func TestEveryExampleConfigIsCovered(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(exampleConfigDir(t), "*.yaml"))
	if err != nil {
		t.Fatalf("glob configs: %v", err)
	}

	missing := make(map[string]bool, len(exampleConfigs))
	for _, config := range exampleConfigs {
		missing[config.file] = true
	}
	for _, path := range paths {
		name := filepath.Base(path)
		if !missing[name] {
			t.Errorf("%s has no expectation in exampleConfigs", name)
		}
		delete(missing, name)
	}
	for name := range missing {
		t.Errorf("exampleConfigs expects %s, but the file is missing", name)
	}
}

// TestDecodeRejectsUnknownKeys covers the defect the sample configs shipped
// with: "event:" instead of "events:" is ignored by a default decoder, so the
// selector list vanished without an error.
func TestDecodeRejectsUnknownKeys(t *testing.T) {
	typo := `{
  "name": "typo",
  "event": ["sun.rise"],
  "range": {"pre": "2m", "post": "1h"},
  "exec": [["echo", "hi"]]
}`
	if _, err := decodeOperation([]byte(typo)); err == nil {
		t.Fatal(`decode accepted the unknown key "event"`)
	}

	// The same document with the right key must decode, so the failure above is
	// about the key and not about the rest of the document.
	correct := bytes.Replace([]byte(typo), []byte(`"event"`), []byte(`"events"`), 1)
	op, err := decodeOperation(correct)
	if err != nil {
		t.Fatalf("decode with \"events\" failed: %v", err)
	}
	if !slices.Equal(op.Events, []string{"sun.rise"}) {
		t.Fatalf("events = %v, want [sun.rise]", op.Events)
	}
}

// TestDecodeRejectsSecondDocument makes sure a file cannot silently carry an
// operation that nothing reads.
func TestDecodeRejectsSecondDocument(t *testing.T) {
	const one = `{"name": "a", "events": ["sun.rise"], "range": {"pre": "2m", "post": "1h"}, "exec": [["true"]]}`
	data := one + "\n" + one
	if _, err := decodeOperation([]byte(data)); err == nil {
		t.Fatal("decode accepted two documents")
	}
}

// TestValidateRejectsInvalidOperations covers the selector and range rules the
// sample configs have to satisfy.
func TestValidateRejectsInvalidOperations(t *testing.T) {
	valid := Operation{
		Name:   "valid",
		Events: []string{"sun.rise"},
		Range:  Range{Pre: "2m", Post: "1h"},
		Exec:   [][]string{{"echo", "hi"}},
	}
	if err := validateOperation(valid); err != nil {
		t.Fatalf("validateOperation(valid) = %v, want nil", err)
	}

	tests := []struct {
		name   string
		mutate func(*Operation)
		want   error // non-nil when the error must match with errors.Is
	}{
		{name: "no event", mutate: func(op *Operation) { op.Events = nil }},
		{
			name:   "unknown event",
			mutate: func(op *Operation) { op.Events = []string{"sun.sunrise"} },
			want:   calc.ErrInvalidSelector,
		},
		{
			name:   "empty event",
			mutate: func(op *Operation) { op.Events = []string{""} },
			want:   calc.ErrInvalidSelector,
		},
		{name: "unparsable pre", mutate: func(op *Operation) { op.Range.Pre = "nope" }},
		{name: "negative post", mutate: func(op *Operation) { op.Range.Post = "-1m" }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			op := valid
			op.Events = slices.Clone(valid.Events)
			tc.mutate(&op)

			err := validateOperation(op)
			if err == nil {
				t.Fatalf("validateOperation(%+v) succeeded, want an error", op)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("validateOperation error = %v, want %v", err, tc.want)
			}
		})
	}
}
