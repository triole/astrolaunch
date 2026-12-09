package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"astrolaunch/src/launch"

	"github.com/alecthomas/kong"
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
		{
			name:  "windows path in double quotes",
			input: `copy "C:\foo\bar.txt" "D:\baz.txt"`,
			want:  []string{"copy", `C:\foo\bar.txt`, `D:\baz.txt`},
		},
		{
			name:  "windows path with space",
			input: `"C:\Program Files\app.exe"`,
			want:  []string{`C:\Program Files\app.exe`},
		},
		{
			name:  "backslash before ordinary char",
			input: `echo a\nb`,
			want:  []string{"echo", `a\nb`},
		},
		{
			name:  "escaped double quote",
			input: `echo \"hi\"`,
			want:  []string{"echo", `"hi"`},
		},
		{
			name:  "escaped backslash",
			input: `echo a\\b`,
			want:  []string{"echo", `a\b`},
		},
		{
			name:  "backslash in double quotes",
			input: `echo "a\b"`,
			want:  []string{"echo", `a\b`},
		},
		{
			name:  "escaped quote in double quotes",
			input: `echo "a\"b"`,
			want:  []string{"echo", `a"b`},
		},
		{
			name:  "adjacent quoted segments",
			input: `echo a"b c"d`,
			want:  []string{"echo", "ab cd"},
		},
		{name: "tab separated", input: "echo\tdate", want: []string{"echo", "date"}},
		{name: "only whitespace", input: " \t\n", want: nil},
		{name: "unterminated single quote", input: `echo 'hi`, wantErr: true},
		{name: "unterminated double quote", input: `echo "hi`, wantErr: true},
		{name: "trailing backslash is literal", input: `echo hi\`, want: []string{"echo", `hi\`}},
		{name: "lone trailing backslash", input: `echo \`, want: []string{"echo", `\`}},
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
			if !slices.Equal(got, tc.want) {
				t.Fatalf("splitCommand(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestExecOperations(t *testing.T) {
	ops, err := execOperations(
		[]string{"date", `echo "this is dawn"`},
		[]string{"sun.dawn"}, "1m", "2h",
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
		selectors := op.Events
		if len(selectors) != 1 || selectors[0] != "sun.dawn" {
			t.Fatalf("operation %q events = %v", op.Name, selectors)
		}
		if op.Range.Pre != "1m" || op.Range.Post != "2h" {
			t.Fatalf("operation %q range = %+v", op.Name, op.Range)
		}
		if len(op.Exec) != 1 {
			t.Fatalf("operation %q has %d commands, want 1", op.Name, len(op.Exec))
		}
	}

	if !slices.Equal(ops[0].Exec[0], []string{"date"}) {
		t.Fatalf("first command = %#v", ops[0].Exec[0])
	}
	if !slices.Equal(ops[1].Exec[0], []string{"echo", "this is dawn"}) {
		t.Fatalf("second command = %#v", ops[1].Exec[0])
	}
}

func TestExecOperationsMultipleEvents(t *testing.T) {
	ops, err := execOperations(
		[]string{"date"},
		[]string{"sun.dawn", "sun.dusk"}, "1m", "2h",
	)
	if err != nil {
		t.Fatalf("execOperations error: %v", err)
	}
	for _, op := range ops {
		if !slices.Equal(op.Events, []string{"sun.dawn", "sun.dusk"}) {
			t.Fatalf("operation %q events = %v", op.Name, op.Events)
		}
	}
}

func TestExecOperationsRequiresEvent(t *testing.T) {
	if _, err := execOperations([]string{"date"}, nil, "1m", "2h"); err == nil {
		t.Fatal("execOperations() succeeded without an event")
	}
}

func TestExecOperationsErrors(t *testing.T) {
	tests := []struct {
		name string
		cmds []string
		pre  string
		post string
	}{
		{name: "unterminated quote", cmds: []string{`echo "hi`}, pre: "1m", post: "2h"},
		{name: "empty command", cmds: []string{"  "}, pre: "1m", post: "2h"},
		{name: "empty executable", cmds: []string{`""`}, pre: "1m", post: "2h"},
		{name: "invalid pre", cmds: []string{"date"}, pre: "nope", post: "2h"},
		{name: "invalid post", cmds: []string{"date"}, pre: "1m", post: "nope"},
		{name: "negative pre", cmds: []string{"date"}, pre: "-1m", post: "2h"},
		{name: "negative post", cmds: []string{"date"}, pre: "1m", post: "-1m"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := execOperations(tc.cmds, []string{"sun.dawn"}, tc.pre, tc.post); err == nil {
				t.Fatal("execOperations() succeeded, want error")
			}
		})
	}
}

func TestExecOperationsErrorNamesCommand(t *testing.T) {
	raw := `echo "hi`
	_, err := execOperations([]string{raw}, []string{"sun.dawn"}, "1m", "2h")
	if err == nil {
		t.Fatal("execOperations() succeeded, want error")
	}
	quoted := fmt.Sprintf("%q", raw)
	if !strings.Contains(err.Error(), quoted) {
		t.Fatalf("error %q does not contain command %q", err, quoted)
	}
}

func TestExecEventFlag(t *testing.T) {
	old := cli
	t.Cleanup(func() { cli = old })

	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr bool
	}{
		{
			name: "repeated",
			args: []string{"exec", "--event", "sun.dawn", "--event", "sun.dusk"},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name: "short alias",
			args: []string{"exec", "-e", "sun.dawn", "-e", "sun.dusk"},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name: "comma separated",
			args: []string{"exec", "--event", "sun.dawn,sun.dusk"},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name:    "missing value",
			args:    []string{"exec", "--event"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli = old
			cli.Exec.Event = nil
			parser := kong.Must(&cli, kongOptions()...)
			_, err := parser.Parse(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) succeeded, want error", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.args, err)
			}
			if !slices.Equal(cli.Exec.Event, tc.want) {
				t.Fatalf("Event = %#v, want %#v", cli.Exec.Event, tc.want)
			}
		})
	}
}

func TestCalcEventFlag(t *testing.T) {
	old := cli
	t.Cleanup(func() { cli = old })

	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr bool
	}{
		{
			name: "repeated",
			args: []string{"calc", "--event", "sun.dawn", "--event", "sun.dusk"},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name: "short alias",
			args: []string{"calc", "-e", "sun.dawn", "-e", "moon.rise"},
			want: []string{"sun.dawn", "moon.rise"},
		},
		{
			name: "comma separated",
			args: []string{"calc", "--event", "sun.dawn,sun.dusk"},
			want: []string{"sun.dawn", "sun.dusk"},
		},
		{
			name:    "missing value",
			args:    []string{"calc", "--event"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli = old
			cli.Calc.Event = nil
			parser := kong.Must(&cli, kongOptions()...)
			_, err := parser.Parse(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) succeeded, want error", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.args, err)
			}
			if !slices.Equal(cli.Calc.Event, tc.want) {
				t.Fatalf("Event = %#v, want %#v", cli.Calc.Event, tc.want)
			}
		})
	}
}

func TestExecForceFlag(t *testing.T) {
	old := cli
	t.Cleanup(func() { cli = old })

	tests := []struct {
		name string
		args []string
		want bool
	}{
		{
			name: "default",
			args: []string{"exec", "-e", "sun.dawn", "--cmd", "date"},
			want: false,
		},
		{
			name: "short alias",
			args: []string{"exec", "-f", "-e", "sun.dawn", "--cmd", "date"},
			want: true,
		},
		{
			name: "long flag",
			args: []string{"exec", "--force", "-e", "sun.dawn", "--cmd", "date"},
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli = old
			cli.Exec.Force = false
			parser := kong.Must(&cli, kongOptions()...)
			if _, err := parser.Parse(tc.args); err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.args, err)
			}
			if cli.Exec.Force != tc.want {
				t.Fatalf("Force = %v, want %v", cli.Exec.Force, tc.want)
			}
		})
	}
}

func TestExecTimeoutDefault(t *testing.T) {
	old := cli
	t.Cleanup(func() { cli = old })
	cli = cliOptions{}

	parser := kong.Must(&cli, kongOptions()...)
	if _, err := parser.Parse([]string{"exec", "--event", "sun.dawn"}); err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	timeout, err := parseExecTimeout(cli.Exec.ExecTimeout)
	if err != nil {
		t.Fatalf("parseExecTimeout(%q) error: %v", cli.Exec.ExecTimeout, err)
	}
	if timeout != launch.DefaultExecTimeout {
		t.Fatalf("exec timeout default = %s, want %s", timeout, launch.DefaultExecTimeout)
	}
	if timeout != 5*time.Minute {
		t.Fatalf("exec timeout default = %s, want 5m", timeout)
	}
}

func TestExecCmdFlag(t *testing.T) {
	old := cli
	t.Cleanup(func() { cli = old })

	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr bool
	}{
		{
			name: "repeated",
			args: []string{"exec", "--cmd", "date", "--cmd", "echo hi"},
			want: []string{"date", "echo hi"},
		},
		{
			name: "short alias",
			args: []string{"exec", "-x", "date", "-x", "echo hi"},
			want: []string{"date", "echo hi"},
		},
		{
			name: "comma preserved",
			args: []string{"exec", "--cmd", "echo a,b"},
			want: []string{"echo a,b"},
		},
		{
			name:    "positional rejected",
			args:    []string{"exec", "date"},
			wantErr: true,
		},
		{
			name:    "missing value",
			args:    []string{"exec", "--cmd"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli = old
			cli.Exec.Cmd = nil
			parser := kong.Must(&cli, kongOptions()...)
			_, err := parser.Parse(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) succeeded, want error", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.args, err)
			}
			if !slices.Equal(cli.Exec.Cmd, tc.want) {
				t.Fatalf("Cmd = %#v, want %#v", cli.Exec.Cmd, tc.want)
			}
		})
	}
}
