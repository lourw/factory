package factory

import (
	"strings"
	"testing"

	"factory/internal/tui"
)

func setStyledErr(t *testing.T, v bool) {
	old := styledErr
	styledErr = v
	t.Cleanup(func() { styledErr = old })
}

func TestErrLine(t *testing.T) {
	setStyledErr(t, false)
	if got := errLine("x"); got != "factory: x" {
		t.Fatalf("plain errLine = %q", got)
	}
	styledErr = true
	got := errLine("x")
	if !strings.Contains(got, "\x1b[") {
		t.Fatalf("styled errLine has no escape: %q", got)
	}
	if s := tui.Strip(got); s != "factory: x" {
		t.Fatalf("stripped errLine = %q", s)
	}
}

func TestWarnLine(t *testing.T) {
	setStyledErr(t, false)
	if got := warnLine("x"); got != "warning: x" {
		t.Fatalf("plain warnLine = %q", got)
	}
	styledErr = true
	got := warnLine("x")
	if !strings.Contains(got, "\x1b[") {
		t.Fatalf("styled warnLine has no escape: %q", got)
	}
	if s := tui.Strip(got); s != "warning: x" {
		t.Fatalf("stripped warnLine = %q", s)
	}
}
