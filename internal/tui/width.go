package tui

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var csi = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")

// Strip removes CSI escape sequences from s.
func Strip(s string) string {
	return csi.ReplaceAllString(s, "")
}

// Width returns the number of visible runes in s, ignoring CSI escapes.
func Width(s string) int {
	return utf8.RuneCountInString(Strip(s))
}

// Truncate shortens s to visible width n, ending with "…" when cut.
// Escapes before the cut are kept, and a reset is appended if s had any.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if Width(s) <= n {
		return s
	}
	var b strings.Builder
	count := 0
	for i := 0; i < len(s) && count < n-1; {
		if loc := csi.FindStringIndex(s[i:]); loc != nil && loc[0] == 0 {
			b.WriteString(s[i : i+loc[1]])
			i += loc[1]
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(s[i : i+size])
		i += size
		count++
	}
	b.WriteString("…")
	if strings.Contains(s, "\x1b") {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// Pad right-pads s with spaces to visible width n. It never truncates.
func Pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-Width(s)))
}
