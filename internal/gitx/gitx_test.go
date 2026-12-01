package gitx

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init")
	return dir
}

func TestOutAndRun(t *testing.T) {
	dir := newRepo(t)
	branch, err := Out(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || branch != "main" {
		t.Fatalf("Out(rev-parse --abbrev-ref HEAD) = %q, %v; want %q, nil", branch, err, "main")
	}
	if _, err := Out(dir, "bogus"); err == nil || !strings.HasPrefix(err.Error(), "git bogus:") {
		t.Fatalf("Out(bogus) error = %v; want message starting %q", err, "git bogus:")
	}
	if _, ok := Run(dir, "bogus"); ok {
		t.Fatal("Run(bogus) ok = true; want false")
	}
}

func TestBranchAndCleanState(t *testing.T) {
	dir := newRepo(t)
	if !BranchExists(dir, "main") {
		t.Fatal("BranchExists(main) = false; want true")
	}
	if BranchExists(dir, "nope") {
		t.Fatal("BranchExists(nope) = true; want false")
	}
	if !IsClean(dir) {
		t.Fatal("IsClean = false on fresh repo; want true")
	}
	if err := os.WriteFile(filepath.Join(dir, "junk.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if IsClean(dir) {
		t.Fatal("IsClean = true after untracked file; want false")
	}
	if got := ConflictedFiles(dir); got != nil {
		t.Fatalf("ConflictedFiles = %v; want nil", got)
	}
	if MergeInProgress(dir) {
		t.Fatal("MergeInProgress = true; want false")
	}
	if RebaseInProgress(dir) {
		t.Fatal("RebaseInProgress = true; want false")
	}
}

func TestGitxImportsOnlyStdlib(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		pf, err := parser.ParseFile(fset, file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range pf.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			first := path
			if i := strings.Index(path, "/"); i >= 0 {
				first = path[:i]
			}
			if strings.Contains(first, ".") {
				t.Errorf("%s imports %q: first element %q contains a dot (external module)", file, path, first)
			}
			if strings.HasPrefix(path, "factory/") {
				t.Errorf("%s imports %q: must not import factory packages", file, path)
			}
		}
	}
}
