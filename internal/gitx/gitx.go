// Package gitx runs git processes. It knows nothing about factory's store.
package gitx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Out runs git in dir and returns the trimmed stdout.
func Out(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Run runs git in dir and returns combined output and success.
func Run(dir string, args ...string) (string, bool) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err == nil
}

// BranchExists reports whether the named branch exists in the repo at root.
func BranchExists(root, name string) bool {
	return exec.Command("git", "-C", root, "show-ref", "--verify", "--quiet", "refs/heads/"+name).Run() == nil
}

// IsAncestor reports whether commit a is an ancestor of commit b.
func IsAncestor(dir, a, b string) bool {
	return exec.Command("git", "-C", dir, "merge-base", "--is-ancestor", a, b).Run() == nil
}

// TreeKey hashes the worktree's full content (tracked + untracked, honoring
// .gitignore) via a temporary index, leaving the real index alone. "" on error.
func TreeKey(dir string) string {
	f, err := os.CreateTemp("", "factory-index-*")
	if err != nil {
		return ""
	}
	idx := f.Name()
	f.Close()
	os.Remove(idx) // git wants to create it itself
	defer os.Remove(idx)
	defer os.Remove(idx + ".lock")
	var out []byte
	for _, args := range [][]string{{"read-tree", "HEAD"}, {"add", "-A"}, {"write-tree"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+idx)
		if out, err = cmd.Output(); err != nil {
			return ""
		}
	}
	return strings.TrimSpace(string(out))
}

// IsClean reports whether the worktree at dir has no changes.
func IsClean(dir string) bool {
	out, ok := Run(dir, "status", "--porcelain")
	return ok && out == ""
}

// PathExists reports whether a git internal path (e.g. "MERGE_HEAD") exists.
func PathExists(dir, name string) bool {
	p, ok := Run(dir, "rev-parse", "--git-path", name)
	if !ok {
		return false
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	_, err := os.Stat(p)
	return err == nil
}

// RebaseInProgress reports whether a rebase is in progress in dir.
func RebaseInProgress(dir string) bool {
	return PathExists(dir, "rebase-merge") || PathExists(dir, "rebase-apply")
}

// MergeInProgress reports whether a merge is in progress in dir.
func MergeInProgress(dir string) bool { return PathExists(dir, "MERGE_HEAD") }

// ConflictedFiles lists the paths with unresolved conflicts in dir.
func ConflictedFiles(dir string) []string {
	out, _ := Run(dir, "diff", "--name-only", "--diff-filter=U")
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// WorktreeOwners maps branch name → worktree path for every checked-out worktree.
func WorktreeOwners(root string) map[string]string {
	out, _ := Run(root, "worktree", "list", "--porcelain")
	owners := map[string]string{}
	path := ""
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "worktree "):
			path = strings.TrimPrefix(l, "worktree ")
		case strings.HasPrefix(l, "branch refs/heads/"):
			owners[strings.TrimPrefix(l, "branch refs/heads/")] = path
		}
	}
	return owners
}

// RemoveWorktree removes the worktree at path, falling back to deleting it.
func RemoveWorktree(root, path string) {
	if _, ok := Run(root, "worktree", "remove", "--force", path); !ok {
		os.RemoveAll(path)
	}
}

// FindRoot returns the main repo root (shared by worktrees), else the cwd.
func FindRoot() string {
	wd, _ := os.Getwd()
	if c, err := Out(wd, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		if filepath.Base(c) == ".git" {
			return filepath.Dir(c)
		}
		if top, err := Out(wd, "rev-parse", "--show-toplevel"); err == nil {
			return top
		}
	}
	return wd
}

// Top is the toplevel of the worktree containing the cwd (where gates and tests run).
// The DB always lives at the main repo root (FindRoot).
func Top() string {
	wd, _ := os.Getwd()
	if top, err := Out(wd, "rev-parse", "--show-toplevel"); err == nil {
		return top
	}
	return FindRoot()
}
