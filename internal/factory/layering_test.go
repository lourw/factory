package factory

import (
	"os"
	"strings"
	"testing"
)

// TestFactoryGitHelpersDelegate guards the layering: internal/factory must not
// start git processes itself; its helpers delegate to internal/gitx.
func TestFactoryGitHelpersDelegate(t *testing.T) {
	for _, f := range []string{"git.go", "store.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(b), `exec.Command("git"`) {
			t.Errorf("%s starts git processes itself; delegate to internal/gitx", f)
		}
	}
}

// TestOnlyStoreGoTouchesDB guards the layering: only store.go may reach for the
// database handle; every other file goes through internal/store methods.
// Test files are exempt: fixtures may poke the DB directly.
func TestOnlyStoreGoTouchesDB(t *testing.T) {
	des, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, de := range des {
		f := de.Name()
		if !strings.HasSuffix(f, ".go") || f == "store.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(b), "s.db") {
			t.Errorf("%s references s.db; only store.go may touch the DB directly", f)
		}
	}
}

// TestStoreGoHasNoGitOrUI guards the layering: store.go only writes rows. Git calls
// live in git.go, UI copy in ui.go.
func TestStoreGoHasNoGitOrUI(t *testing.T) {
	b, err := os.ReadFile("store.go")
	if err != nil {
		t.Fatalf("read store.go: %v", err)
	}
	for _, want := range []string{"gitx.", "gitOut(", "gitRun(", "findRoot(", "featureWorktree(", "parkWorktree(", "mainBranch", "nextStep", "exec.Command"} {
		if strings.Contains(string(b), want) {
			t.Errorf("store.go contains %q; git calls belong in git.go, UI copy in ui.go", want)
		}
	}
}
