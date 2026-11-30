package factory

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestRunMergesTwoTaskFeature drives the real scheduler loop in-process
// (cmdRun) against the stub agent and asserts a ready 2-task feature merges
// as a single conventional squash commit on the factory branch.
func TestRunMergesTwoTaskFeature(t *testing.T) {
	if testing.Short() {
		t.Skip("in-process run test skipped under -short")
	}
	s := newRunRepo(t)
	it := readyFeature(t, s, "Two tasks", 2)
	g := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", s.root}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
		return strings.TrimSpace(string(out))
	}
	mainBefore := g("rev-parse", "main")

	cmdRun(parseArgs([]string{"--slots", "1"}))

	got := s.item(strconv.Itoa(it.ID))
	if got.Status != "merged" {
		t.Fatalf("status = %s (needs-you reason: %q), want merged\nnewest log:\n%s",
			got.Status, got.ParkReason, newestRunLog(t, s))
	}
	for _, tk := range s.tasks(got) {
		if tk.Status != "verified" {
			t.Errorf("task T%d status = %s, want verified", tk.N, tk.Status)
		}
	}
	if subj := g("log", "-1", "--format=%s", "factory"); subj != "feat(core): Two tasks" {
		t.Errorf("factory HEAD subject = %q, want %q", subj, "feat(core): Two tasks")
	}
	if n := g("rev-list", "--count", "main..factory"); n != "1" {
		t.Errorf("squash commits on factory = %s, want 1", n)
	}
	body := g("show", "factory:feature-"+strconv.Itoa(it.ID)+".txt")
	if !strings.Contains(body, "T1") || !strings.Contains(body, "T2") {
		t.Errorf("feature-%d.txt on factory = %q, want it to contain T1 and T2", it.ID, body)
	}
	if stat := g("show", "--stat", "--format=", "factory"); !strings.Contains(stat, ".factory/history/") {
		t.Errorf("squash commit does not carry item history:\n%s", stat)
	}
	if after := g("rev-parse", "main"); after != mainBefore {
		t.Errorf("main moved: %s -> %s", mainBefore, after)
	}
}

// newestRunLog returns the tail of the most recently modified file under
// s.root/.factory/logs so a failed run can be debugged from the test output.
func newestRunLog(t *testing.T, s *Store) string {
	t.Helper()
	var newest string
	var newestMod time.Time
	_ = filepath.WalkDir(filepath.Join(s.root, ".factory", "logs"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if fi, err := d.Info(); err == nil && fi.ModTime().After(newestMod) {
			newest, newestMod = p, fi.ModTime()
		}
		return nil
	})
	if newest == "" {
		return "(no run logs)"
	}
	b, err := os.ReadFile(newest)
	if err != nil {
		return newest + ": " + err.Error()
	}
	const maxTail = 4000
	if len(b) > maxTail {
		b = b[len(b)-maxTail:]
	}
	return newest + " (tail):\n" + string(b)
}
