package main

import (
	"fmt"
	"strings"
)

// splitCommand splits a command line into an argv slice. It supports single
// quotes, double quotes, and backslash escapes. It does not expand variables
// or globs and does not invoke a shell.
func splitCommand(line string) ([]string, error) {
	var args []string
	var current strings.Builder
	inSingle := false
	inDouble := false
	escaped := false
	started := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		if escaped {
			current.WriteByte(c)
			escaped = false
			started = true
			continue
		}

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
				if i+1 >= len(line) {
					return nil, fmt.Errorf("unterminated escape in double quotes")
				}
				i++
				current.WriteByte(line[i])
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
			escaped = true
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

	if escaped {
		return nil, fmt.Errorf("unterminated escape at end of command")
	}
	if inSingle {
		return nil, fmt.Errorf("unterminated single quote")
	}
	if inDouble {
		return nil, fmt.Errorf("unterminated double quote")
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
