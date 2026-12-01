package factory

import (
	"bytes"
	"os"
	"testing"
)

// TestRunnerFilesStaySmall proves the run.go split: the runner code lives in
// seven focused files, each under 400 lines, and run.go is gone.
func TestRunnerFilesStaySmall(t *testing.T) {
	for _, name := range []string{"runner.go", "scheduler.go", "agent.go", "jobs.go", "merge.go", "recover.go", "cmd_run.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if n := bytes.Count(b, []byte("\n")); n > 400 {
			t.Errorf("%s: %d lines, want ≤ 400", name, n)
		}
	}
	if _, err := os.Stat("run.go"); err == nil {
		t.Errorf("run.go still exists; its declarations belong in the split files")
	}
}
