package factory

import (
	"os"

	"factory/internal/tui"
)

// styledErr reports whether error and warning prefixes on stderr get color.
var styledErr = tui.Enabled(os.Stderr)

// errLine formats msg as a factory error line, with a bold red prefix on a terminal.
func errLine(msg string) string {
	if styledErr {
		return tui.Bold.Add(tui.Red).S("factory:") + " " + msg
	}
	return "factory: " + msg
}

// warnLine formats msg as a warning line, with a yellow prefix on a terminal.
func warnLine(msg string) string {
	if styledErr {
		return tui.Yellow.S("warning:") + " " + msg
	}
	return "warning: " + msg
}
