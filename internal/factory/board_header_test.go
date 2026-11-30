package factory

import (
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestPlainHeader(t *testing.T) {
	h := boardHealth{
		integration: "factory: abc | +0 ahead of main",
		run:         "run active (pid 42)",
		install:     "ok",
		agents:      "opencode",
		gate:        "4 checks, last PASS 2m ago",
		worktrees:   1,
		stale:       2,
		projects:    3,
		mapStale:    "map stale (5 merged since)",
	}
	want := "factory: abc | +0 ahead of main | run active (pid 42)\n" +
		"install ok | agents opencode | gate 4 checks, last PASS 2m ago | worktrees 1 | stale 2 | projects 3 | map stale (5 merged since)\n"
	if got := plainHeader(h); got != want {
		t.Errorf("plainHeader =\n%q\nwant\n%q", got, want)
	}

	h.run = ""
	h.mapStale = ""
	want = "factory: abc | +0 ahead of main\n" +
		"install ok | agents opencode | gate 4 checks, last PASS 2m ago | worktrees 1 | stale 2 | projects 3\n"
	if got := plainHeader(h); got != want {
		t.Errorf("plainHeader (no run/map) =\n%q\nwant\n%q", got, want)
	}
}

func TestStyledHeader(t *testing.T) {
	withStyled(t, true)

	h := boardHealth{
		integration: "factory: abc | +0 ahead of main",
		run:         "run active (pid 42)",
		install:     "missing",
		agents:      "opencode",
		gate:        "4 checks, last FAIL (test) 2m ago",
		worktrees:   1,
		stale:       2,
		projects:    3,
		mapStale:    "map stale (5 merged since)",
	}
	out := styledHeader(h)
	for _, want := range []string{
		tui.Bold.S("factory:"),
		tui.Red.S("4 checks, last FAIL (test) 2m ago"),
		tui.Red.S("missing"),
		tui.Yellow.S("2"),
		tui.Yellow.S(h.mapStale),
		tui.Green.S(h.run),
		tui.Gray.S("gate"),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("styledHeader missing %q in %q", want, out)
		}
	}

	h.gate = "4 checks, last PASS 2m ago"
	h.install = "ok"
	h.stale = 0
	out = styledHeader(h)
	if !strings.Contains(out, tui.Green.S(h.gate)) {
		t.Errorf("styledHeader missing green gate in %q", out)
	}
	if !strings.Contains(out, " ok") {
		t.Errorf("styledHeader missing plain ok in %q", out)
	}
	if strings.Contains(out, tui.Red.S("ok")) {
		t.Errorf("styledHeader colored ok red: %q", out)
	}
	if strings.Contains(out, tui.Yellow.S("0")) {
		t.Errorf("styledHeader colored zero stale yellow: %q", out)
	}
}

func TestHeaderShowsFactoryConflict(t *testing.T) {
	h := boardHealth{
		integration: "factory: abc | +0 ahead of main",
		conflict:    "factory conflicts with main: a.go",
		install:     "ok",
		agents:      "opencode",
		gate:        "4 checks, last PASS 2m ago",
		worktrees:   1,
		stale:       2,
		projects:    3,
	}
	out := plainHeader(h)
	first := strings.SplitN(out, "\n", 2)[0]
	if !strings.HasSuffix(first, " | factory conflicts with main: a.go") {
		t.Errorf("plainHeader first line = %q, want suffix %q", first, " | factory conflicts with main: a.go")
	}

	withStyled(t, true)
	out = styledHeader(h)
	if !strings.Contains(out, tui.Yellow.S(h.conflict)) {
		t.Errorf("styledHeader missing yellow conflict in %q", out)
	}
}
