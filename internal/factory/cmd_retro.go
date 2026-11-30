package factory

import (
	"fmt"
	"strconv"
	"strings"
)

// cmdRetro prints what changed since the code map was last saved (or --since).
func cmdRetro(a Args) {
	s := cur()
	since := s.docUpdated("map", 0, 0)
	if v := a.Flags["since"]; v != "" {
		// A unix timestamp is a large number; anything else (id, slug) names an item.
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 1e6 {
			since = f
		} else {
			since = s.item(v).Created
		}
	}
	fmt.Print(retroDigest(s, since))
}

// briefRetro is the overseer's retro job: refresh the code map and lessons from what merged
// since the map was saved.
func briefRetro(s *Store) string {
	return joinParts([]string{
		"# Retro brief: refresh the code map and lessons",
		"Budget: " + budgetFor(s).Reading,
		fmt.Sprintf("worktree: %s (branch %s). Read only; change state only with the factory commands below.", integrationWorktree(s), integrationBranch),
		section("What merged since the map was saved", retroDigest(s, s.docUpdated("map", 0, 0))),
		section("Current code map", s.getDoc("map", 0, 0)),
		optSection("Project lessons", stripComments(s.getDoc("lessons", 0, 0))),
		"## Your job\n" +
			"- Check the merged items and changed files against the map; read code only where the map may now be wrong.\n" +
			"- Rewrite only the map sections that changed; keep everything still true, word for word. The map must stay 120 lines or fewer.\n" +
			"- Add 1-3 lessons only for friction that recurred (the same park reason or finding across items). None is the usual answer.\n" +
			"- If nothing in the map is out of date and no lesson is warranted, change nothing.\n",
		"## Commands\n- map: factory write map <<'EOF'\n  <the whole map>\n  EOF\n- lessons: factory write lessons --append <<'EOF'\n  - <lesson>\n  EOF",
		"## Return (end your reply with exactly)\nDECISION: updated | unchanged\nREASON: <one line: which map sections or lessons changed>",
	})
}

// capped renders up to max lines, then "+N more".
func capped(lines []string, max int) []string {
	if len(lines) <= max {
		return lines
	}
	return append(lines[:max:max], fmt.Sprintf("+%d more", len(lines)-max))
}

// shortStat compresses `git show --shortstat` output to " (N files, +I/-D)"; "" if unparsable.
func shortStat(out string) string {
	files, ins, del := -1, 0, 0
	for _, part := range strings.Split(strings.TrimSpace(out), ",") {
		f := strings.Fields(part)
		if len(f) < 2 {
			return ""
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			return ""
		}
		switch {
		case strings.HasPrefix(f[1], "file"):
			files = n
		case strings.HasPrefix(f[1], "insertion"):
			ins = n
		case strings.HasPrefix(f[1], "deletion"):
			del = n
		}
	}
	if files < 0 {
		return ""
	}
	unit := "files"
	if files == 1 {
		unit = "file"
	}
	return fmt.Sprintf(" (%d %s, +%d/-%d)", files, unit, ins, del)
}

// retroDigest builds the retro digest; git sections are omitted when git fails.
func retroDigest(s *Store, since float64) string {
	var b strings.Builder
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			lines = []string{"none"}
		}
		fmt.Fprintf(&b, "## %s\n%s\n\n", title, strings.Join(lines, "\n"))
	}
	merged := s.mergedSince(since)
	var ms, parks, fixes []string
	firstSha := ""
	for _, it := range merged {
		line := fmt.Sprintf("%s %s: %s", fid(it.ID), kindScope(it), it.Title)
		if it.MergedSha != "" {
			if out, ok := gitRun(s.root, "show", "--shortstat", "--format=", it.MergedSha); ok {
				line += shortStat(out)
			}
		}
		ms = append(ms, line)
		if firstSha == "" && it.MergedSha != "" {
			firstSha = it.MergedSha
		}
		if it.ParkReason != "" {
			parks = append(parks, fmt.Sprintf("%s parked: %s", fid(it.ID), it.ParkReason))
		}
		for _, t := range s.tasks(it) {
			if t.Fixes > 0 {
				fixes = append(fixes, fmt.Sprintf("%s T%d: %d (%s)", fid(it.ID), t.N, t.Fixes, t.Title))
			}
			for _, l := range strings.Split(s.getDoc("verify", it.ID, t.N), "\n") {
				if l = strings.TrimSpace(l); strings.HasPrefix(l, "- [blocking]") {
					parks = append(parks, fmt.Sprintf("%s T%d %s", fid(it.ID), t.N, l))
				}
			}
		}
	}
	section("Merged since", capped(ms, 20))
	if firstSha != "" {
		if out, ok := gitRun(s.root, "diff", "--stat=100", firstSha+"^", integrationBranch); ok && out != "" {
			lines := strings.Split(out, "\n")
			last := lines[len(lines)-1]
			section("Files changed", append([]string{last}, capped(lines[:len(lines)-1], 15)...))
		}
	}
	section("Needs-you and findings", capped(parks, 10))
	section("Fix rounds", capped(fixes, 10))
	m := "none"
	if body := s.getDoc("map", 0, 0); body != "" {
		m = fmt.Sprintf("%d lines", len(strings.Split(strings.TrimRight(body, "\n"), "\n")))
	}
	section("Map", []string{m})
	return b.String()
}
