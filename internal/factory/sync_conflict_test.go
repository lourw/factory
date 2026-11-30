package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGiveUpRebaseRecordsNote(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	commit := func(msg string) {
		if out, err := exec.Command("git", "-C", dir, "add", "-A").CombinedOutput(); err != nil {
			t.Fatalf("add: %s", out)
		}
		if out, err := exec.Command("git", "-C", dir, "commit", "-qm", msg).CombinedOutput(); err != nil {
			t.Fatalf("commit %s: %s", msg, out)
		}
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("base\n"), 0o644)
	commit("base")
	if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "-b", "factory").CombinedOutput(); err != nil {
		t.Fatalf("checkout factory: %s", out)
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("factory\n"), 0o644)
	commit("factory change")
	if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "main").CombinedOutput(); err != nil {
		t.Fatalf("checkout main: %s", out)
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("main\n"), 0o644)
	commit("main change")
	if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "factory").CombinedOutput(); err != nil {
		t.Fatalf("checkout factory: %s", out)
	}
	if out, err := exec.Command("git", "-C", dir, "rebase", "main").CombinedOutput(); err == nil {
		t.Fatalf("expected rebase to conflict: %s", out)
	}

	s := openStore(dir, true)
	r := newRunner(s, 1)
	r.giveUpRebase(dir, conflictedFiles(dir))

	if rebaseInProgress(dir) {
		t.Fatal("rebase should be aborted")
	}
	if got := s.factoryConflict(); !strings.Contains(got, "a.txt") {
		t.Fatalf("note missing conflicted file: %q", got)
	}
	if !r.rebaseGaveUp.Load() {
		t.Fatal("rebaseGaveUp should be set")
	}
	if r.mergePaused != "" {
		t.Fatalf("merging should not pause: %q", r.mergePaused)
	}

	// A later syncFactory must skip the rebase (no agent launched) and keep merging.
	r.factoryWT = dir
	sha := git(dir, "rev-parse", "HEAD")
	if !r.syncFactory(Item{}) {
		t.Fatal("syncFactory should return true after giving up")
	}
	if got := git(dir, "rev-parse", "HEAD"); got != sha {
		t.Fatalf("HEAD changed: %s -> %s", sha, got)
	}
}
