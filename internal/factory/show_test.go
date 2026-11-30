package factory

import (
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestShowItemStyling(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Show cmd")
	s.exec("INSERT INTO tasks(item_id,n,title,covers,fixes) VALUES(?,1,'a','AC1',0)", it.ID)
	s.event(it.ID, "status", "ready", 0)

	withStyled(t, false)
	plain := captureStdout(t, func() { showItem(s, it, 8) })
	for _, want := range []string{"status: backlog", "[ ] T1:", "recent:"} {
		if !strings.Contains(plain, want) {
			t.Errorf("plain output missing %q:\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "\x1b") {
		t.Errorf("plain output has escapes:\n%q", plain)
	}

	withStyled(t, true)
	out := captureStdout(t, func() { showItem(s, it, 8) })
	for _, want := range []string{"\x1b[", "○"} {
		if !strings.Contains(out, want) {
			t.Errorf("styled output missing %q:\n%q", want, out)
		}
	}
	if !strings.Contains(tui.Strip(out), "status: backlog") {
		t.Errorf("stripped styled output missing status:\n%s", tui.Strip(out))
	}
}
