package factory

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStageHistory(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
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

	s := newTestStore(t)
	r := newRunner(s, 1)
	it := addItem(s, "Stage me")
	s.putDoc("spec", "the spec", it.ID, 0)
	r.stageHistory(it, dir)

	out, err := exec.Command("git", "-C", dir, "diff", "--cached", "--name-only").CombinedOutput()
	if err != nil {
		t.Fatalf("diff: %s", out)
	}
	rel := filepath.ToSlash(filepath.Join(".factory", "history", fid(it.ID)+"-"+it.Slug, "item.json"))
	staged := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, want := range []string{rel, ".factory/history/_project/gate.json"} {
		if !contains(staged, want) {
			t.Fatalf("%s not staged: %v", want, staged)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	var h struct{ Status string }
	if err := json.Unmarshal(b, &h); err != nil || h.Status != "merged" {
		t.Fatalf("status: %q %v", h.Status, err)
	}
}

func TestStageHistoryUnderIgnoredFactoryDir(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	ensureExclude(dir)
	// A tracked .gitignore that ignores .factory/ as a whole outranks the
	// info/exclude re-include, so plain `git add` stages nothing.
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".factory/\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	if out, err := exec.Command("git", "-C", dir, "commit", "-qm", "init").CombinedOutput(); err != nil {
		t.Fatalf("commit: %s", out)
	}

	s := newTestStore(t)
	r := newRunner(s, 1)
	it := addItem(s, "Ignore me")
	s.putDoc("spec", "the spec", it.ID, 0)
	r.stageHistory(it, dir)

	out, err := exec.Command("git", "-C", dir, "diff", "--cached", "--name-only").CombinedOutput()
	if err != nil {
		t.Fatalf("diff: %s", out)
	}
	rel := filepath.ToSlash(filepath.Join(".factory", "history", fid(it.ID)+"-"+it.Slug, "item.json"))
	staged := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, want := range []string{rel, ".factory/history/_project/gate.json"} {
		if !contains(staged, want) {
			t.Fatalf("%s not staged: %v", want, staged)
		}
	}
}
