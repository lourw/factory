package factory

import (
	"os"
	"regexp"
	"strings"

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

var logTSRe = regexp.MustCompile(`^\d\d:\d\d:\d\d `)

var logWordRe = regexp.MustCompile(`\b(merged|landed|parked|blocked|failed|FAIL|stopping|held|paused|killing)\b`)

var logWordStyle = map[string]tui.Style{
	"merged": tui.Green, "landed": tui.Green,
	"parked": tui.Red, "blocked": tui.Red, "failed": tui.Red, "FAIL": tui.Red,
	"stopping": tui.Yellow, "held": tui.Yellow, "paused": tui.Yellow, "killing": tui.Yellow,
}

// styleLogLine colors a plain run-log line: gray timestamp, cyan job tags,
// colored outcome words, bold "== " headers. Unchanged when not styled.
func styleLogLine(line string) string {
	if !styled {
		return line
	}
	prefix, rest := "", line
	if logTSRe.MatchString(line) {
		prefix, rest = st(tui.Gray, line[:8])+" ", line[9:]
	}
	if strings.HasPrefix(rest, "== ") {
		return prefix + st(tui.Bold, rest)
	}
	words := func(seg string) string {
		return logWordRe.ReplaceAllStringFunc(seg, func(w string) string { return st(logWordStyle[w], w) })
	}
	var b strings.Builder
	b.WriteString(prefix)
	last := 0
	for _, m := range tagRe.FindAllStringIndex(rest, -1) {
		b.WriteString(words(rest[last:m[0]]))
		b.WriteString(st(tui.Cyan, rest[m[0]:m[1]]))
		last = m[1]
	}
	b.WriteString(words(rest[last:]))
	return b.String()
}

// termCols is the width of the terminal on stdout.
func termCols() int { return tui.Cols(os.Stdout) }
