package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
