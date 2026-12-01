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
