package factory

import (
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestCleanMessages(t *testing.T) {
	t.Run("plain", func(t *testing.T) {
		withStyled(t, false)
		cases := map[string][2]string{
			"removed": {cleanRemovedLine("/w", "b"), "removed /w (needs-you; branch b kept)\n"},
			"kept":    {cleanKeptLine("/w"), "kept needs-you worktree /w\n"},
			"prompt":  {cleanPrompt("007", "T", "r"), "remove needs-you worktree 007 T (r)? [y/N] "},
			"need":    {cleanNeedLine(), "needs a model → /factory-feature refresh:\n"},
			"summary": {cleanSummary(2), "clean: 2 worktree(s) removed\n"},
		}
		for name, c := range cases {
			if c[0] != c[1] {
				t.Errorf("%s: got %q, want %q", name, c[0], c[1])
			}
		}
	})
	t.Run("styled", func(t *testing.T) {
		withStyled(t, true)
		if got := cleanRemovedLine("/w", "b"); got != tui.Green.S("removed")+" /w (needs-you; branch b kept)\n" {
			t.Errorf("removed: %q", got)
		}
		if got := cleanKeptLine("/w"); got != tui.Gray.S("kept")+" needs-you worktree /w\n" {
			t.Errorf("kept: %q", got)
		}
		if got := cleanPrompt("007", "T", "r"); got != tui.Bold.S("remove needs-you worktree 007 T (r)? [y/N]")+" " {
			t.Errorf("prompt: %q", got)
		}
		if got := cleanNeedLine(); got != tui.Yellow.S("needs a model → /factory-feature refresh:")+"\n" {
			t.Errorf("need: %q", got)
		}
		if got := cleanSummary(2); !strings.HasPrefix(got, tui.Bold.S("clean: 2 worktree(s) removed")) {
			t.Errorf("summary: %q", got)
		}
	})
}
