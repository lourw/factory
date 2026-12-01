package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"factory/internal/tui"
)

// landRepo creates a throwaway git repo on `main` with one commit. If
// withFactory, a `factory` branch exists one commit ahead, and main is
// checked out again.
func landRepo(t *testing.T, withFactory bool) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	ensureExclude(dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	if out, err := exec.Command("git", "-C", dir, "commit", "-qm", "init").CombinedOutput(); err != nil {
		t.Fatalf("commit: %s", out)
	}
	if withFactory {
		if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "-b", integrationBranch).CombinedOutput(); err != nil {
			t.Fatalf("checkout -b factory: %s", out)
		}
		os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o644)
		exec.Command("git", "-C", dir, "add", "-A").Run()
		if out, err := exec.Command("git", "-C", dir, "commit", "-qm", "factory work").CombinedOutput(); err != nil {
			t.Fatalf("commit: %s", out)
		}
		if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "main").CombinedOutput(); err != nil {
			t.Fatalf("checkout main: %s", out)
		}
	}
	return dir
}

func TestLandFactoryFastForwards(t *testing.T) {
	dir := landRepo(t, true)
	s := openStore(dir, true)
	var logged []string
	err := landFactory(s, func(format string, a ...any) {
		logged = append(logged, fmt.Sprintf(format, a...))
	})
	if err != nil {
		t.Fatalf("landFactory: %v", err)
	}
	if main, f := git(dir, "rev-parse", "main"), git(dir, "rev-parse", integrationBranch); main != f {
		t.Fatalf("main %s != factory %s after landing", main, f)
	}
	found := false
	for _, l := range logged {
		if strings.Contains(l, "commit(s) landed") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no %q line in logged output %v", "commit(s) landed", logged)
	}
}

func TestLandFactoryRefusesOnConflictNote(t *testing.T) {
	dir := landRepo(t, true)
	// Move main ahead so it is no longer an ancestor of factory.
	if out, err := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-qm", "m").CombinedOutput(); err != nil {
		t.Fatalf("commit on main: %s", out)
	}
	s := openStore(dir, true)
	if err := s.setFactoryConflictErr("factory conflicts with main: a.txt"); err != nil {
		t.Fatal(err)
	}
	before := git(dir, "rev-parse", "main")
	err := landFactory(s, func(string, ...any) {})
	if err == nil {
		t.Fatal("expected an error while the conflict note applies")
	}
	if !strings.Contains(err.Error(), "factory conflicts with main: a.txt") {
		t.Fatalf("error %q does not contain the conflict note", err)
	}
	if after := git(dir, "rev-parse", "main"); after != before {
		t.Fatalf("main moved from %s to %s despite the refusal", before, after)
	}
}

func TestLandFactoryClearsStaleConflictNote(t *testing.T) {
	dir := landRepo(t, true) // main is an ancestor of factory: the note no longer applies
	s := openStore(dir, true)
	if err := s.setFactoryConflictErr("factory conflicts with main: a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := landFactory(s, func(string, ...any) {}); err != nil {
		t.Fatalf("landFactory: %v", err)
	}
	if got := s.factoryConflict(); got != "" {
		t.Fatalf("conflict note %q not cleared", got)
	}
}

func TestLandFactoryNoFactoryBranch(t *testing.T) {
	dir := landRepo(t, false)
	s := openStore(dir, true)
	var logged []string
	err := landFactory(s, func(format string, a ...any) {
		logged = append(logged, fmt.Sprintf(format, a...))
	})
	if err == nil {
		t.Fatal("expected an error when there is no factory branch")
	}
	if !strings.Contains(err.Error(), "no `factory` branch") {
		t.Fatalf("error %q does not mention the missing factory branch", err)
	}
}

func TestLandLines(t *testing.T) {
	cases := []struct {
		got  func() string
		want string
	}{
		{func() string { return landedLine("main", "abcd1234", "2") }, "main → abcd1234 (2 commit(s) landed)"},
		{func() string { return pushedLine("main", "origin") }, "pushed main to origin"},
		{func() string { return divergedLine("main") }, "main has diverged; rebasing factory onto it in a temporary worktree"},
		{func() string { return upToDateLine("main", "abcd1234") }, "main is already at factory (abcd1234)"},
	}
	withStyled(t, false)
	for _, c := range cases {
		if got := c.got(); got != c.want {
			t.Errorf("plain line = %q, want %q", got, c.want)
		}
	}
	withStyled(t, true)
	for _, c := range cases {
		got := c.got()
		if !strings.Contains(got, "\x1b[") {
			t.Errorf("styled line %q has no escape sequence", got)
		}
		if tui.Strip(got) != c.want {
			t.Errorf("stripped styled line differs:\n got %q\nwant %q", got, c.want)
		}
	}
}
