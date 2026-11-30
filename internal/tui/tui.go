// Package tui renders styled output for interactive terminals. Callers check Enabled and fall back to plain text.
package tui

import (
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// Enabled reports whether f is an interactive terminal that should get styled
// output: a char device, with NO_COLOR and FACTORY_PLAIN unset and TERM not dumb.
func Enabled(f *os.File) bool {
	st, err := f.Stat()
	isChar := err == nil && st.Mode()&os.ModeCharDevice != 0
	return enabled(isChar, os.Getenv)
}

func enabled(isChar bool, getenv func(string) string) bool {
	if !isChar {
		return false
	}
	if getenv("NO_COLOR") != "" || getenv("FACTORY_PLAIN") != "" {
		return false
	}
	return getenv("TERM") != "dumb"
}

// Cols returns the terminal width of f, falling back to $COLUMNS, then 100.
func Cols(f *os.File) int {
	n := 0
	if ws, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ); err == nil {
		n = int(ws.Col)
	}
	return cols(n, os.Getenv("COLUMNS"))
}

func cols(ws int, env string) int {
	if ws > 0 {
		return ws
	}
	if n, err := strconv.Atoi(env); err == nil && n > 0 {
		return n
	}
	return 100
}
