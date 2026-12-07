package main

import (
	"errors"
	"strings"
)

// splitCommand splits a command line into an argv slice. Single and double
// quotes group arguments. Outside quotes, a backslash escapes whitespace, a
// quote, or another backslash; inside double quotes, it escapes '"' and '\\'.
// Other backslashes are literal. It does not expand variables or globs and
// does not invoke a shell.
func splitCommand(line string) ([]string, error) {
	var args []string
	var current strings.Builder
	inSingle := false
	inDouble := false
	started := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		if inSingle {
			if c == '\'' {
				inSingle = false
			} else {
				current.WriteByte(c)
			}
			started = true
			continue
		}

		if inDouble {
			switch c {
			case '"':
				inDouble = false
			case '\\':
				if i+1 < len(line) && (line[i+1] == '"' || line[i+1] == '\\') {
					i++
					current.WriteByte(line[i])
				} else {
					current.WriteByte('\\')
				}
			default:
				current.WriteByte(c)
			}
			started = true
			continue
		}

		switch {
		case isCommandSpace(c):
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		case c == '\\':
			switch {
			case i+1 >= len(line):
				return nil, errors.New("unterminated escape at end of command")
			case isEscapableOutsideQuotes(line[i+1]):
				i++
				current.WriteByte(line[i])
			default:
				current.WriteByte('\\')
			}
			started = true
		case c == '\'':
			inSingle = true
			started = true
		case c == '"':
			inDouble = true
			started = true
		default:
			current.WriteByte(c)
			started = true
		}
	}

	if inSingle {
		return nil, errors.New("unterminated single quote")
	}
	if inDouble {
		return nil, errors.New("unterminated double quote")
	}
	if started {
		args = append(args, current.String())
	}
	return args, nil
}

func isCommandSpace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

func isEscapableOutsideQuotes(c byte) bool {
	return isCommandSpace(c) || c == '\'' || c == '"' || c == '\\'
}
