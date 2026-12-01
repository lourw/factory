package factory

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"factory/internal/gitx"
	"factory/internal/tui"
)

const integrationBranch = "factory"

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// worktreeTop: see gitx.Top.
func worktreeTop() string {
	return gitx.Top()
}

// worktreesBase is where this project's worktrees live: config worktree_root, else
// $XDG_DATA_HOME/factory/worktrees/<project>-<hash>.
func worktreesBase(s *Store) string {
	if p := s.cfg("worktree_root", ""); p != "" {
		if !filepath.IsAbs(p) {
			p = filepath.Join(s.root, p)
		}
		return filepath.Clean(p)
	}
	h := sha1.Sum([]byte(s.root))
	return filepath.Join(dataDir(), "worktrees", filepath.Base(s.root)+"-"+hex.EncodeToString(h[:])[:6])
}

// integrationWorktree is the transient worktree for `factory` (slot "int"), used by run and land.
func integrationWorktree(s *Store) string { return filepath.Join(worktreesBase(s), "_factory") }

func featureDirName(it Item) string { return fid(it.ID) + "-" + it.Slug }

func slotPath(s *Store, n int) string {
	return filepath.Join(worktreesBase(s), fmt.Sprintf("slot-%d", n))
}

func parkedPath(s *Store, it Item) string {
	return filepath.Join(worktreesBase(s), "parked-"+featureDirName(it))
}

// featureWorktree is where an item's worktree is: its slot path while in flight,
// parked-NNN-slug while needs-you, else the legacy NNN-slug path.
func featureWorktree(s *Store, it Item) string {
	switch {
	case it.Slot > 0:
		return slotPath(s, it.Slot)
	case isNeedsYou(it):
		return parkedPath(s, it)
	}
	return filepath.Join(worktreesBase(s), featureDirName(it))
}

// parkWorktree frees an item's slot by moving its worktree to parked-NNN-slug
// (or removing it, keeping the branch, if the move fails).
func parkWorktree(s *Store, it Item) {
	if it.Slot == 0 {
		return
	}
	src, dst := slotPath(s, it.Slot), parkedPath(s, it)
	if !dirExists(src) {
		return
	}
	if dirExists(dst) {
		removeWorktree(s.root, dst)
	}
	if _, ok := gitRun(s.root, "worktree", "move", src, dst); !ok {
		removeWorktree(s.root, src)
	}
}

// needsYou frees an item's slot (worktree kept, see parkWorktree) and puts it back in
// backlog with a "needs you:" note; backlog planning skips it until the note is cleared.
func (s *Store) needsYouErr(it Item, reason string) error {
	parkWorktree(s, it)
	if _, err := s.execErr("UPDATE items SET park_reason=?, slot=0 WHERE id=?", "needs you: "+reason, it.ID); err != nil {
		return err
	}
	return s.setStatusErr(it, "backlog", "needs you: "+reason)
}

// slotOf names the slot a worktree directory belongs to: "N" for slot-N, "int" for the
// integration worktree, "main" for the user's checkout, else the directory name.
func slotOf(s *Store, dir string) string {
	base := filepath.Base(dir)
	switch {
	case strings.HasPrefix(base, "slot-"):
		return strings.TrimPrefix(base, "slot-")
	case base == "_factory":
		return "int"
	case filepath.Clean(dir) == filepath.Clean(s.root):
		return "main"
	}
	return base
}

// branchExists: see gitx.BranchExists.
func branchExists(root, name string) bool {
	return gitx.BranchExists(root, name)
}

// isAncestor: see gitx.IsAncestor.
func isAncestor(dir, a, b string) bool {
	return gitx.IsAncestor(dir, a, b)
}

// gitRun: see gitx.Run.
func gitRun(dir string, args ...string) (string, bool) {
	return gitx.Run(dir, args...)
}

// treeKey: see gitx.TreeKey.
func treeKey(dir string) string {
	return gitx.TreeKey(dir)
}

// isClean: see gitx.IsClean.
func isClean(dir string) bool {
	return gitx.IsClean(dir)
}

// gitPathExists: see gitx.PathExists.
func gitPathExists(dir, name string) bool {
	return gitx.PathExists(dir, name)
}

// rebaseInProgress: see gitx.RebaseInProgress.
func rebaseInProgress(dir string) bool {
	return gitx.RebaseInProgress(dir)
}

// mergeInProgress: see gitx.MergeInProgress.
func mergeInProgress(dir string) bool {
	return gitx.MergeInProgress(dir)
}

// conflictedFiles: see gitx.ConflictedFiles.
func conflictedFiles(dir string) []string {
	return gitx.ConflictedFiles(dir)
}

// gitOut: see gitx.Out.
func gitOut(dir string, args ...string) (string, error) {
	return gitx.Out(dir, args...)
}

// findRoot: see gitx.FindRoot.
func findRoot() string {
	return gitx.FindRoot()
}

// rerunPlan computes what a rerun of task n touches: task n itself, plus every
// built/verified task whose commit descends from task n's commit (or, when the
// worktree has no git, every built/verified task after n). from records the parent
// of task n's commit; it is empty when there is no git or rev-parse fails.
func rerunPlan(s *Store, it Item, n int, ts []Task) (affected []int, from string) {
	var tn Task
	for _, t := range ts {
		if t.N == n {
			tn = t
		}
	}
	dir := featureWorktree(s, it)
	hasGit := tn.Sha != "" && dirExists(dir)
	for _, t := range ts {
		switch {
		case t.N == n:
		case t.Sha == "" || (t.Status != "built" && t.Status != "verified"):
			continue
		case hasGit:
			if _, err := gitOut(dir, "merge-base", "--is-ancestor", tn.Sha, t.Sha); err != nil {
				continue
			}
		case t.N < n:
			continue
		}
		affected = append(affected, t.N)
	}
	if hasGit {
		if f, err := gitOut(dir, "rev-parse", tn.Sha+"^"); err == nil {
			from = f
		}
	}
	return affected, from
}

// mainBranchErr returns the branch factory treats as main (meta main_branch, else main/master/current).
func mainBranchErr(s *Store) (string, error) {
	if b := s.meta("main_branch"); b != "" {
		return b, nil
	}
	b := ""
	switch {
	case branchExists(s.root, "main"):
		b = "main"
	case branchExists(s.root, "master"):
		b = "master"
	default:
		cur, err := gitOut(s.root, "symbolic-ref", "--short", "HEAD")
		if err != nil || cur == "" {
			return "", errors.New("can't determine the main branch; pass --main <branch>")
		}
		b = cur
	}
	if err := s.setMetaErr("main_branch", b); err != nil {
		return "", err
	}
	return b, nil
}

// ensureIntegrationErr creates the `factory` branch (from main) if missing and a fresh, transient
// worktree for it. Any leftover worktree from a crashed run is removed first.
func ensureIntegrationErr(s *Store) (string, error) {
	ensureExclude(s.root)
	mb, err := mainBranchErr(s)
	if err != nil {
		return "", err
	}
	if !branchExists(s.root, integrationBranch) {
		if _, err := gitOut(s.root, "branch", integrationBranch, mb); err != nil {
			return "", err
		}
	}
	wt := integrationWorktree(s)
	if owner, ok := worktreeOwners(s.root)[integrationBranch]; ok && owner != wt {
		return "", fmt.Errorf("the factory branch is checked out in %s; switch away from the factory branch first", owner)
	}
	if dirExists(wt) {
		removeWorktree(s.root, wt)
	}
	gitRun(s.root, "worktree", "prune")
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		return "", err
	}
	if _, err := gitOut(s.root, "worktree", "add", "-q", wt, integrationBranch); err != nil {
		return "", err
	}
	return wt, nil
}

func teardownIntegration(s *Store) {
	removeWorktree(s.root, integrationWorktree(s))
	gitRun(s.root, "worktree", "prune")
}

// ---------------------------------------------------------------- run lock

func lockPath(root string) string { return filepath.Join(root, ".factory", "run.lock") }

// activeRun returns the pid of a live `factory run`, or 0.
func activeRun(root string) int {
	pid, _ := activeRunLog(root)
	return pid
}

// activeRunLog returns the pid of a live `factory run` and the path of its
// log file, or 0, "". Lock files from older factories hold only a pid, so
// the log path may be empty while the pid is live.
func activeRunLog(root string) (int, string) {
	b, err := os.ReadFile(lockPath(root))
	if err != nil {
		return 0, ""
	}
	lines := strings.SplitN(string(b), "\n", 3)
	pid, _ := strconv.Atoi(strings.TrimSpace(lines[0]))
	if pid <= 0 || syscall.Kill(pid, 0) != nil {
		return 0, ""
	}
	logPath := ""
	if len(lines) > 1 {
		logPath = strings.TrimSpace(lines[1])
	}
	return pid, logPath
}

func acquireRunLockErr(root, logPath string) error {
	if pid := activeRun(root); pid != 0 {
		return fmt.Errorf("a factory run is already active (pid %d)", pid)
	}
	return os.WriteFile(lockPath(root), []byte(strconv.Itoa(os.Getpid())+"\n"+logPath+"\n"), 0o644)
}

func releaseRunLock(root string) { os.Remove(lockPath(root)) }

// stopRun sends SIGTERM to the active run and returns its pid, or 0 if none
// is live. With kill it sends a second SIGTERM, which the runner treats as kill.
func stopRun(root string, kill bool) (int, error) {
	pid := activeRun(root)
	if pid == 0 {
		return 0, nil
	}
	err := syscall.Kill(pid, syscall.SIGTERM)
	if kill {
		time.Sleep(200 * time.Millisecond)
		if err2 := syscall.Kill(pid, syscall.SIGTERM); err == nil {
			err = err2
		}
	}
	return pid, err
}

// worktreeOwners: see gitx.WorktreeOwners.
func worktreeOwners(root string) map[string]string {
	return gitx.WorktreeOwners(root)
}

// removeWorktree: see gitx.RemoveWorktree.
func removeWorktree(root, path string) {
	gitx.RemoveWorktree(root, path)
}

// ---------------------------------------------------------------- land

// landedLine, pushedLine, divergedLine and upToDateLine build the land status
// lines; they are plain text when output is unstyled.
func landedLine(mb, sha, n string) string {
	return st(tui.Green, mb+" → ") + st(tui.Green.Add(tui.Bold), sha) + st(tui.Green, " ("+n+" commit(s) landed)")
}

func pushedLine(mb, remote string) string {
	return st(tui.Green, "pushed "+mb+" to "+remote)
}

func divergedLine(mb string) string {
	return st(tui.Yellow, mb+" has diverged; rebasing factory onto it in a temporary worktree")
}

func upToDateLine(mb, sha string) string {
	return st(tui.Gray, mb+" is already at factory ("+sha+")")
}

// landFactory fast-forwards (or rebases, then fast-forwards) the main branch
// to the factory branch, reporting progress through logf. It returns an error
// instead of exiting, so other callers can land without dying on failure.
func landFactory(s *Store, logf func(string, ...any)) error {
	mb, err := mainBranchErr(s)
	if err != nil {
		return err
	}
	if !branchExists(s.root, integrationBranch) {
		return fmt.Errorf("no `factory` branch yet (nothing has been merged)")
	}
	if note := s.factoryConflict(); note != "" {
		if !isAncestor(s.root, mb, integrationBranch) {
			return fmt.Errorf("%s; run `factory run` to retry the resolve or rebase factory onto %s manually, then land", note, mb)
		}
		if err := s.setFactoryConflictErr(""); err != nil {
			return err
		}
	}
	owners := worktreeOwners(s.root)
	mainWT, mainOut := owners[mb]
	if mainOut && !isClean(mainWT) {
		return fmt.Errorf("%s is checked out in %s with uncommitted changes; commit or stash them first", mb, mainWT)
	}
	f, err := gitOut(s.root, "rev-parse", integrationBranch)
	if err != nil {
		return fmt.Errorf("read the factory branch: %w", err)
	}
	m, err := gitOut(s.root, "rev-parse", mb)
	if err != nil {
		return fmt.Errorf("read %s: %w", mb, err)
	}
	if f == m {
		logf("%s", upToDateLine(mb, f[:8]))
		return nil
	}
	if !isAncestor(s.root, m, f) {
		if owner, ok := owners[integrationBranch]; ok {
			return fmt.Errorf("%s has diverged and factory must be rebased, but factory is checked out in %s; switch away from the factory branch first", mb, owner)
		}
		logf("%s", divergedLine(mb))
		tmp := integrationWorktree(s) // slot "int": same path as during runs, so caches stay valid
		removeWorktree(s.root, tmp)
		gitRun(s.root, "worktree", "prune")
		if err := os.MkdirAll(filepath.Dir(tmp), 0o755); err != nil {
			return fmt.Errorf("create the worktree directory: %w", err)
		}
		if _, err := gitOut(s.root, "worktree", "add", "-q", "--detach", tmp, integrationBranch); err != nil {
			return fmt.Errorf("add the rebase worktree: %w", err)
		}
		defer teardownLand(s, tmp)
		if out, ok := gitRun(tmp, "rebase", "-q", mb); !ok {
			gitRun(tmp, "rebase", "--abort")
			return fmt.Errorf("rebasing factory onto %s hit conflicts (%s).\nRun `factory run` (the overseer resolves them in its pre-merge rebase) or rebase manually, then land again.", mb, firstLine(out))
		}
		ok, summary, err := runSetup(s, tmp, 0)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("setup failed in the rebased tree:\n%s", summary)
		}
		ok, summary, err = runGate(s, tmp, 0, 0, nil)
		if err != nil {
			return err
		}
		logf("%s", summary)
		if !ok {
			return fmt.Errorf("gate failed on factory rebased onto %s; not landing", mb)
		}
		nf, err := gitOut(tmp, "rev-parse", "HEAD")
		if err != nil {
			return fmt.Errorf("read the rebased factory tip: %w", err)
		}
		if _, err := gitOut(s.root, "update-ref", "refs/heads/"+integrationBranch, nf, f); err != nil {
			return fmt.Errorf("move the factory ref: %w", err)
		}
		f = nf
	}
	n, err := gitOut(s.root, "rev-list", "--count", m+".."+f)
	if err != nil {
		return err
	}
	if mainOut {
		if out, ok := gitRun(mainWT, "merge", "--ff-only", "-q", integrationBranch); !ok {
			return fmt.Errorf("fast-forward failed: %s", out)
		}
	} else {
		if _, err := gitOut(s.root, "update-ref", "refs/heads/"+mb, f, m); err != nil {
			return fmt.Errorf("fast-forward %s: %w", mb, err)
		}
	}
	logf("%s", landedLine(mb, f[:8], n))
	dir := s.root
	if mainOut {
		dir = mainWT
	}
	if hook := s.cfg("post_land", ""); hook != "" {
		cmd := exec.Command("bash", "-c", hook)
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
		cmd.Env = append(os.Environ(), "FACTORY_LANDED_RANGE="+m+".."+f)
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, warnLine(fmt.Sprintf("post_land failed: %v (land already happened)", err)))
		}
	}
	return nil
}

// ---------------------------------------------------------------- gc

var dirIDRe = regexp.MustCompile(`^(\d{3,})-`)

// gc removes worktrees of merged/dropped (and optionally needs-you) items plus unknown dirs.
// Returns the number of worktrees removed.
func gc(s *Store, needsYou bool, quiet bool) int {
	base := worktreesBase(s)
	entries, _ := os.ReadDir(base)
	removed := 0
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		path := filepath.Join(base, e.Name())
		reason := ""
		var it *Item
		name := e.Name()
		if strings.HasPrefix(name, "slot-") {
			// a slot belongs to whichever in-flight item holds that slot number
			n, _ := strconv.Atoi(strings.TrimPrefix(name, "slot-"))
			rows, err := s.itemsErr("WHERE slot=? AND status IN ('building','judging','merging')", n)
			if err != nil || len(rows) > 0 {
				continue
			}
			reason = "free slot"
		} else {
			name = strings.TrimPrefix(name, "parked-")
			if m := dirIDRe.FindStringSubmatch(name); m != nil {
				id, _ := strconv.Atoi(m[1])
				rows, err := s.itemsErr("WHERE id=?", id)
				if err != nil {
					continue // keep the worktree when the item can't be read
				}
				if len(rows) == 1 && featureDirName(rows[0]) == name {
					it = &rows[0]
				}
			}
			switch {
			case it == nil:
				reason = "unknown"
			case it.Status == "merged" || it.Status == "dropped":
				reason = it.Status
			case isNeedsYou(*it) && needsYou:
				reason = "needs-you"
			case isNeedsYou(*it) || it.Status == "ready":
				continue // needs-you, or waiting for a slot: keep for inspection/resume
			case it.Slot > 0:
				reason = "superseded by its slot worktree"
			default:
				continue
			}
		}
		removeWorktree(s.root, path)
		if it != nil && (it.Status == "merged" || it.Status == "dropped") && branchExists(s.root, branchName(*it)) {
			gitRun(s.root, "branch", "-D", branchName(*it))
		}
		removed++
		if !quiet {
			fmt.Printf("removed %s (%s)\n", path, reason)
		}
	}
	gitRun(s.root, "worktree", "prune")
	// orphan feature branches: item missing, merged or dropped, and not checked out
	refs, _ := gitRun(s.root, "for-each-ref", "--format=%(refname:short)", "refs/heads/factory-wip/")
	owners := worktreeOwners(s.root)
	for _, b := range strings.Fields(refs) {
		if _, out := owners[b]; out {
			continue
		}
		m := dirIDRe.FindStringSubmatch(strings.TrimPrefix(b, "factory-wip/"))
		keep := false
		if m != nil {
			id, _ := strconv.Atoi(m[1])
			rows, err := s.itemsErr("WHERE id=?", id)
			if err != nil {
				continue // keep the branch when the item can't be read
			}
			if len(rows) == 1 && branchName(rows[0]) == b {
				keep = rows[0].Status != "merged" && rows[0].Status != "dropped"
			}
		}
		if !keep {
			gitRun(s.root, "branch", "-D", b)
			if !quiet {
				fmt.Printf("deleted branch %s\n", b)
			}
		}
	}
	return removed
}
