package graph

import (
	"os"
	"strconv"
)

// terminalWidth returns the terminal width, preferring COLUMNS and falling back
// to an ioctl on stdout. It returns 0 when no width is known.
func terminalWidth() int {
	if value := os.Getenv("COLUMNS"); value != "" {
		if width, err := strconv.Atoi(value); err == nil && width > 0 {
			return width
		}
	}
	return terminalColumns()
}
