package factory

import (
	"strings"
	"testing"
	"time"

	"factory/internal/tui"
)

func TestFmtElapsed(t *testing.T) {
	cases := map[time.Duration]string{
		42 * time.Second:   "42s",
		65 * time.Second:   "1m05s",
		3720 * time.Second: "1h02m",
	}
	for d, want := range cases {
		if got := fmtElapsed(d); got != want {
			t.Errorf("fmtElapsed(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestStatusLines(t *testing.T) {
	r := newRunner(newTestStore(t), 2)
	now := time.Now()
	r.running[1] = "build T1"
	r.runTag[1] = "[001 demo]"
	r.started[1] = now.Add(-65 * time.Second)
	lines := r.statusLines(now)
	if len(lines) != 2 {
		t.Fatalf("got %d lines: %q", len(lines), lines)
	}
	if got := tui.Strip(lines[1]); got != "  [001 demo] build T1  1m05s" {
		t.Errorf("job line = %q", got)
	}
	if got := tui.Strip(lines[0]); !strings.HasPrefix(got, "1/2 slots") {
		t.Errorf("head = %q", got)
	}
	r.stopping.Store(true)
	lines = r.statusLines(now)
	if got := tui.Strip(lines[0]); got != "stopping: waiting for 1 job(s)" {
		t.Errorf("stopping head = %q", got)
	}
	r.reloadTo = "v9.9.9"
	lines = r.statusLines(now)
	if got := tui.Strip(lines[0]); got != "reloading into v9.9.9: waiting for 1 job(s)" {
		t.Errorf("reloading head = %q", got)
	}
}
