package factory

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRunStatusLines(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Demo")
	s.setMeta("run_slots", "3")
	s.setMeta("run_started", strconv.FormatInt(time.Now().Add(-120*time.Second).Unix(), 10))
	withStyled(t, false)

	lines := runStatusLines(s, 42, time.Now())
	if len(lines) != 2 {
		t.Fatalf("idle: got %d lines: %q", len(lines), lines)
	}
	if lines[1] != "  idle" {
		t.Errorf("idle: line 1 = %q, want %q", lines[1], "  idle")
	}

	s.addRunningJob(it.ID, "build T1", "builder")
	lines = runStatusLines(s, 42, time.Now())
	if len(lines) != 2 {
		t.Fatalf("running: got %d lines: %q", len(lines), lines)
	}
	for _, want := range []string{"pid 42", "1/3 slots busy", "up 2m0"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("header missing %q: %q", want, lines[0])
		}
	}
	if !strings.Contains(lines[1], "[001 demo] build T1 · builder · ") {
		t.Errorf("job line = %q, want it to contain %q", lines[1], "[001 demo] build T1 · builder · ")
	}

	s.addRunningJob(0, "retro", "overseer")
	lines = runStatusLines(s, 42, time.Now())
	if len(lines) != 3 || !strings.Contains(lines[1], "[000 retro] retro · overseer · ") {
		t.Errorf("retro job lines = %q, want a [000 retro] line", lines)
	}
}
