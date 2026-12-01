package factory

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestSummaryStyled(t *testing.T) {
	r := newRunner(newTestStore(t), 1)
	r.merged = []string{"001 feat: demo"}
	f, err := os.CreateTemp(t.TempDir(), "run.log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r.logFile = f

	out := captureStdout(t, r.summary)
	for _, want := range []string{"== summary", "merged (1):", "  001 feat: demo", "next: review"} {
		if !strings.Contains(out, want) {
			t.Errorf("plain output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Errorf("plain output has escapes:\n%q", out)
	}

	withStyled(t, true)
	var buf bytes.Buffer
	r.live = tui.NewLive(&buf, 80)
	r.summary()
	for _, want := range []string{"\x1b[32mmerged (1):", "\x1b[1m== summary"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("styled output missing %q:\n%q", want, buf.String())
		}
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "\x1b") {
		t.Errorf("log file has escapes:\n%q", b)
	}
	if !strings.Contains(string(b), "merged (1):") {
		t.Errorf("log file missing merged header:\n%s", b)
	}
}

func TestSummaryNeedsYou(t *testing.T) {
	r := newRunner(newTestStore(t), 1)
	it := addItem(r.s, "Boom")
	r.s.needsYou(it, "boom")
	out := captureStdout(t, r.summary)
	if !strings.Contains(out, "needs you (1):") {
		t.Errorf("plain output missing needs-you section:\n%s", out)
	}
	if !strings.Contains(out, "Boom, needs you: boom") {
		t.Errorf("plain output missing needs-you item line:\n%s", out)
	}
	if strings.Contains(out, "parked (") {
		t.Errorf("plain output still has a parked section:\n%s", out)
	}
}

func TestSummaryShowsFactoryConflict(t *testing.T) {
	r := newRunner(newTestStore(t), 1)
	if err := r.s.setFactoryConflictErr("factory conflicts with main: a.go"); err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "run.log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r.logFile = f

	out := captureStdout(t, r.summary)
	if !strings.Contains(out, "needs you: factory conflicts with main: a.go") {
		t.Errorf("plain output missing factory conflict note:\n%s", out)
	}
}
