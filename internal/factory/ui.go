package factory

import (
	"fmt"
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
	"merging": tui.Blue, "merged": tui.Green, "dropped": tui.Dim,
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

// taskBar renders task progress as colored cells plus " n/m"; dropped tasks
// are not counted, and more than 10 tasks show only the counts.
func taskBar(ts []Task) string {
	m, n := 0, 0
	for _, t := range ts {
		if t.Status == "dropped" {
			continue
		}
		m++
		if t.Status == "verified" {
			n++
		}
	}
	if m == 0 {
		return "-"
	}
	if m > 10 {
		return fmt.Sprintf("%d/%d", n, m)
	}
	var b strings.Builder
	for _, t := range ts {
		switch t.Status {
		case "dropped":
			continue
		case "verified":
			b.WriteString(st(tui.Green, "▰"))
		case "built":
			b.WriteString(st(tui.Yellow, "▰"))
		case "failed", "blocked":
			b.WriteString(st(tui.Red, "▰"))
		default:
			b.WriteString(st(tui.Gray, "▱"))
		}
	}
	b.WriteString(fmt.Sprintf(" %d/%d", n, m))
	return b.String()
}

var kindStyles = map[string]tui.Style{
	"feat": tui.Cyan, "fix": tui.Red, "perf": tui.Magenta, "refactor": tui.Blue,
}

// stKind renders a kind in its color; unknown kinds are gray.
func stKind(kind string) string {
	s, ok := kindStyles[kind]
	if !ok {
		s = tui.Gray
	}
	return st(s, kind)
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

// nextStep is the "next" text per status; %d is filled with the item id.
var nextStep = map[string]string{
	"backlog":  "finish it with /factory-feature, then `factory ready %d`",
	"ready":    "`factory run`",
	"building": "`factory run` (in progress)",
	"judging":  "`factory run` (in progress)",
	"merging":  "`factory run` (in progress)",
	"merged":   "`factory review`, then `factory land`",
	"dropped":  "-",
}

func next(it Item) string {
	f := nextStep[it.Status]
	if !strings.Contains(f, "%") {
		return f
	}
	return fmt.Sprintf(f, it.ID)
}

// nextFor is next with git context: a merged item is done once main contains it.
func nextFor(s *Store, it Item) string {
	if it.Status == "ready" {
		if w := waitingNote(s, it); w != "" {
			return w
		}
	}
	if it.Status == "backlog" {
		if strings.HasPrefix(it.ParkReason, "planner:") {
			reason := strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "planner:"))
			return fmt.Sprintf("needs you: %s; edit the spec, then `factory set %d --replan`", reason, it.ID)
		}
		if strings.HasPrefix(it.ParkReason, "needs you:") {
			reason := strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "needs you:"))
			return fmt.Sprintf("needs you: %s; inspect the worktree (`factory show %d`), then `factory set %d --replan`", reason, it.ID, it.ID)
		}
		if s.cfg("plan_backlog", "on") != "off" && it.Title != "" {
			return "`factory run` plans it (or finish it with /factory-feature)"
		}
	}
	if it.Status != "merged" {
		return next(it)
	}
	mb, err := mainBranchErr(s)
	if err != nil {
		return next(it)
	}
	if isAncestor(s.root, it.MergedSha, mb) {
		return "-"
	}
	return next(it)
}
