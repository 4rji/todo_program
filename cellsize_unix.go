//go:build linux || darwin

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func terminalCellSize() (int, int) {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err == nil && ws.Col > 0 && ws.Row > 0 && ws.Xpixel >= ws.Col && ws.Ypixel >= ws.Row {
		return int(ws.Xpixel / ws.Col), int(ws.Ypixel / ws.Row)
	}
	return 10, 20
}
