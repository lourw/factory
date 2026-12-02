package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFmtRunsFormatFix(t *testing.T) {
	s := newTestStore(t)
	dir := s.root
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	s.exec("INSERT INTO gate(name,cmd,ord,known_failing) VALUES('format_fix','touch fixed',0,0)")
	t.Chdir(dir) // cmdFmt opens its own store via findRoot() → cwd
	out := captureStdout(t, func() { cmdFmt(Args{}) })
	if _, err := os.Stat(filepath.Join(dir, "fixed")); err != nil {
		t.Fatalf("expected format_fix to run (no %q): %v\noutput: %s", "fixed", err, out)
	}
	if !strings.Contains(out, "PASS format_fix") {
		t.Fatalf("output missing PASS format_fix: %s", out)
	}
}

func TestGateExcludesFixRows(t *testing.T) {
	if !gateExcluded("format_fix") {
		t.Fatalf("gateExcluded(format_fix) = false, want true")
	}
	if gateExcluded("format") {
		t.Fatalf("gateExcluded(format) = true, want false")
	}
}
