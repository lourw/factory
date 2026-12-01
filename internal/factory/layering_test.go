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
