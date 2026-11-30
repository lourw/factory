package factory

import (
	"os"

	"factory/internal/tui"
)

// styled is true when stdout is an interactive terminal; plain output is the default.
var styled = tui.Enabled(os.Stdout)

// st styles text when output is styled, and returns it unchanged otherwise.
func st(s tui.Style, text string) string {
	if !styled {
		return text
	}
	return s.S(text)
}

var statusStyles = map[string]tui.Style{
	"backlog": tui.Gray, "ready": tui.Cyan, "building": tui.Yellow, "judging": tui.Magenta,
	"merging": tui.Blue, "merged": tui.Green, "parked": tui.Red, "dropped": tui.Dim,
}

// stStatus renders an item status in its color.
func stStatus(status string) string { return st(statusStyles[status], status) }

var taskGlyphs = map[string]struct {
	g string
	s tui.Style
}{
	"todo": {"○", tui.Gray}, "built": {"◐", tui.Yellow}, "failed": {"✗", tui.Red},
	"verified": {"✓", tui.Green}, "blocked": {"!", tui.Red}, "dropped": {"–", tui.Dim},
}

// stMark renders a task status: the plain mark, or a colored glyph when styled.
func stMark(status string) string {
	g, ok := taskGlyphs[status]
	if !styled || !ok {
		return mark[status]
	}
	return st(g.s, g.g)
}

// termCols is the width of the terminal on stdout.
func termCols() int { return tui.Cols(os.Stdout) }
