package factory

import (
	"bytes"
	"strings"
	"testing"

	"factory/internal/tui"
)

// titleCol returns the column where title starts on its line in out, or -1.
func titleCol(out, title string) int {
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, title); i >= 0 {
			return i
		}
	}
	return -1
}

func TestRenderBoardStyled(t *testing.T) {
	s := newTestStore(t)
	a := addItem(s, "Rate limit")
	addItem(s, "A much longer title here")
	s.setStatus(a, "ready", "")
	items := s.itemsWithStatus(openStatuses)
	withStyled(t, true)

	var buf bytes.Buffer
	renderBoardStyled(&buf, s, items, openStatuses, false)
	out := buf.String()
	for _, want := range []string{"\x1b[", "Rate limit", "A much longer title here", "→ "} {
		if !strings.Contains(out, want) {
			t.Fatalf("grouped output missing %q:\n%s", want, out)
		}
	}
	plain := tui.Strip(out)
	if !strings.Contains(plain, "ready 1") || !strings.Contains(plain, "backlog 1") {
		t.Fatalf("missing status headings with counts:\n%s", plain)
	}

	buf.Reset()
	renderBoardStyled(&buf, s, items, openStatuses, true)
	plain = tui.Strip(buf.String())
	c1, c2 := titleCol(plain, "Rate limit"), titleCol(plain, "A much longer title here")
	if c1 < 0 || c1 != c2 {
		t.Fatalf("flat titles not aligned (%d vs %d):\n%s", c1, c2, plain)
	}
	if !strings.Contains(plain, "→ ") {
		t.Fatalf("flat output missing next step:\n%s", plain)
	}
}
