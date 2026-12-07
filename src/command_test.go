package main

import (
	"reflect"
	"testing"
)

func TestSplitCommand(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{name: "single word", input: "date", want: []string{"date"}},
		{name: "arguments", input: "ls -la /tmp", want: []string{"ls", "-la", "/tmp"}},
		{
			name:  "double quotes",
			input: `echo "this is dawn"`,
			want:  []string{"echo", "this is dawn"},
		},
		{
			name:  "single quotes",
			input: `echo 'this is dawn'`,
			want:  []string{"echo", "this is dawn"},
		},
		{
			name:  "mixed quotes",
			input: `sh -c 'echo "hi"'`,
			want:  []string{"sh", "-c", `echo "hi"`},
		},
		{
			name:  "escaped space",
			input: `echo a\ b`,
			want:  []string{"echo", "a b"},
		},
		{
			name:  "empty quoted argument",
			input: `echo ""`,
			want:  []string{"echo", ""},
		},
		{name: "only whitespace", input: " \t\n", want: nil},
		{name: "unterminated single quote", input: `echo 'hi`, wantErr: true},
		{name: "unterminated double quote", input: `echo "hi`, wantErr: true},
		{name: "trailing escape", input: `echo hi\`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := splitCommand(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("splitCommand(%q) = %#v, want error", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("splitCommand(%q) error: %v", tc.input, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("splitCommand(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestExecOperations(t *testing.T) {
	ops, err := execOperations(
		[]string{"date", `echo "this is dawn"`},
		"sun.dawn", "1m", "2h",
	)
	if err != nil {
		t.Fatalf("execOperations error: %v", err)
	}
	if len(ops) != 2 {
		t.Fatalf("got %d operations, want 2", len(ops))
	}

	if ops[0].Name != "cmd1" || ops[1].Name != "cmd2" {
		t.Fatalf("unexpected names: %q, %q", ops[0].Name, ops[1].Name)
	}
	for _, op := range ops {
		if op.At != "sun.dawn" {
			t.Fatalf("operation %q at = %q", op.Name, op.At)
		}
		if op.Range.Pre != "1m" || op.Range.Post != "2h" {
			t.Fatalf("operation %q range = %+v", op.Name, op.Range)
		}
		if len(op.Exec) != 1 {
			t.Fatalf("operation %q has %d commands, want 1", op.Name, len(op.Exec))
		}
	}

	if !reflect.DeepEqual(ops[0].Exec[0], []string{"date"}) {
		t.Fatalf("first command = %#v", ops[0].Exec[0])
	}
	if !reflect.DeepEqual(ops[1].Exec[0], []string{"echo", "this is dawn"}) {
		t.Fatalf("second command = %#v", ops[1].Exec[0])
	}
}

func TestExecOperationsErrors(t *testing.T) {
	tests := []struct {
		name string
		cmds []string
	}{
		{name: "unterminated quote", cmds: []string{`echo "hi`}},
		{name: "empty command", cmds: []string{"  "}},
		{name: "empty executable", cmds: []string{`""`}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := execOperations(tc.cmds, "sun.dawn", "1m", "2h"); err == nil {
				t.Fatal("execOperations() succeeded, want error")
			}
		})
	}
}
