//go:build darwin || freebsd

package graph

import (
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	rows, columns, xpixel, ypixel uint16
}

// terminalColumns reads the terminal width from stdout.
func terminalColumns() int {
	var size winsize
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
		0, 0, 0,
	)
	if errno != 0 {
		return 0
	}
	return int(size.columns)
}
