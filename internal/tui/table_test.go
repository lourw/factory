package tui

import (
	"strings"
	"testing"
)

func TestTable(t *testing.T) {
	tb := &Table{Indent: "  "}
	tb.Row("a", "bb", "x")
	tb.Row(Red.S("ccc"), "d", "y")
	got := strings.Split(strings.TrimSuffix(Strip(tb.String()), "\n"), "\n")
	want := []string{"  a    bb  x", "  ccc  d   y"}
	if len(got) != len(want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}

	tb = &Table{MaxWidth: 8}
	tb.Row("abc", "a long title")
	line := strings.TrimSuffix(tb.String(), "\n")
	if Width(line) > 8 || !strings.HasSuffix(line, "…") {
		t.Errorf("truncated line = %q (width %d)", line, Width(line))
	}

	tb = &Table{}
	tb.Row("a", "bb", "x")
	tb.Row("long")
	var b strings.Builder
	tb.Render(&b)
	for _, l := range strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n") {
		if strings.HasSuffix(l, " ") {
			t.Errorf("trailing space in %q", l)
		}
	}
}
