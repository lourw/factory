package factory

import (
	"fmt"
	"strconv"
	"strings"
)

// syncFactory rebases the integration branch onto main if main moved. On an unresolved
// conflict it aborts, records a needs-you note, and merging into factory continues.
// it may be the zero Item (start of run).
func (r *runner) syncFactory(it Item) bool {
	mb, err := mainBranchErr(r.s)
	if r.storeErr(it, "main branch", err) {
		return false
	}
	fw := r.factoryWT
	if isAncestor(fw, mb, integrationBranch) {
		if r.storeErr(it, "conflict note", r.s.setFactoryConflictErr("")) {
			return false
		}
		return true
	}
	if r.rebaseGaveUp.Load() {
		return true
	}
	if !isClean(fw) {
		gitRun(fw, "reset", "-q", "--hard")
	}
	r.log("factory: rebasing onto %s", mb)
	out, ok := gitRun(fw, "rebase", "-q", mb)
	if ok {
		r.log("factory: rebased onto %s", mb)
		if r.storeErr(it, "conflict note", r.s.setFactoryConflictErr("")) {
			return false
		}
		return true
	}
	if !rebaseInProgress(fw) {
		r.pauseMerges("rebase onto " + mb + " failed: " + firstLine(out))
		return false
	}
	files := conflictedFiles(fw)
	ref := "-"
	if it.ID != 0 {
		ref = strconv.Itoa(it.ID)
	}
	_, alive := r.agent("factory-overseer", it, "resolve rebase", "resolve "+ref+" --phase rebase", fw)
	if !alive {
		return false
	}
	if rebaseInProgress(fw) || len(conflictedFiles(fw)) > 0 {
		r.giveUpRebase(fw, files)
		return true
	}
	r.log("factory: rebase conflicts resolved")
	if r.storeErr(it, "conflict note", r.s.setFactoryConflictErr("")) {
		return false
	}
	return true
}

const factoryConflictKey = "factory_conflict"

func (s *Store) factoryConflict() string { return s.meta(factoryConflictKey) }

func (s *Store) setFactoryConflictErr(note string) error {
	if note == "" {
		_, err := s.execErr("DELETE FROM meta WHERE key=?", factoryConflictKey)
		return err
	}
	return s.setMetaErr(factoryConflictKey, note)
}

// giveUpRebase aborts an in-progress rebase, records a needs-you note in meta and
// stops further rebase attempts this run; merging into factory continues.
func (r *runner) giveUpRebase(fw string, files []string) {
	gitRun(fw, "rebase", "--abort")
	r.rebaseGaveUp.Store(true)
	mb, err := mainBranchErr(r.s)
	if r.storeErr(Item{}, "give up rebase", err) {
		return
	}
	note := "factory conflicts with " + mb + ": " + orDash(strings.Join(files, ", "))
	if r.storeErr(Item{}, "give up rebase", r.s.setFactoryConflictErr(note)) {
		return
	}
	r.log("needs you: %s; merging into factory continues, land waits", note)
}

func (r *runner) pauseMerges(reason string) {
	r.mu.Lock()
	r.mergePaused = reason
	r.mu.Unlock()
	r.log("merging paused: %s", reason)
}

func (r *runner) mergeJob(it Item) {
	wt := featureWorktree(r.s, it)
	fw := r.factoryWT
	if it.MergedSha == "" {
		if !r.syncFactory(it) || r.killed.Load() {
			return
		}
		base := ""
		if !isAncestor(wt, integrationBranch, "HEAD") {
			if b, ok := gitRun(wt, "merge-base", "HEAD", integrationBranch); ok {
				base = strings.TrimSpace(b)
			}
			out, ok := gitRun(wt, "merge", "--no-edit", "-q", integrationBranch)
			if !ok {
				if len(conflictedFiles(wt)) == 0 {
					gitRun(wt, "merge", "--abort")
					if r.storeErr(it, "needs you", r.s.needsYouErr(it, "merging factory failed: "+firstLine(out))) {
						return
					}
					r.log("%s needs you: merging factory failed", tag(it))
					return
				}
				r.log("%s merge: conflicts with factory in %s", tag(it), strings.Join(conflictedFiles(wt), ", "))
				res, alive := r.agent("factory-overseer", it, "resolve merge", fmt.Sprintf("resolve %d --phase merge", it.ID), wt)
				if !alive {
					return
				}
				if mergeInProgress(wt) || len(conflictedFiles(wt)) > 0 {
					gitRun(wt, "merge", "--abort")
					if r.storeErr(it, "needs you", r.s.needsYouErr(it, "merge conflict with factory unresolved: "+orDash(res["REASON"]))) {
						return
					}
					r.log("%s needs you: merge conflict unresolved", tag(it))
					return
				}
				r.log("%s merge: conflicts resolved", tag(it))
			}
		}
		if r.killed.Load() {
			return
		}
		if ok, summary := runGate(r.s, wt, it.ID, 0, nil); !ok {
			r.gateFailedAfterMerge(it, wt, base, summary)
			return
		}
		if !isClean(fw) {
			gitRun(fw, "reset", "-q", "--hard")
		}
		if out, ok := gitRun(fw, "merge", "--squash", branchName(it)); !ok {
			gitRun(fw, "reset", "-q", "--hard")
			if r.storeErr(it, "needs you", r.s.needsYouErr(it, "squash merge failed: "+firstLine(out))) {
				return
			}
			r.log("%s needs you: squash merge failed", tag(it))
			return
		}
		r.stageHistory(it, fw)
		subject, body := r.mergeMessage(it)
		if _, clean := gitRun(fw, "diff", "--cached", "--quiet"); !clean {
			if out, ok := gitRun(fw, "commit", "-q", "--no-verify", "-m", subject, "-m", body); !ok {
				gitRun(fw, "reset", "-q", "--hard")
				r.storeErr(it, "needs you", r.s.needsYouErr(it, "squash commit failed: "+firstLine(out)))
				return
			}
		}
		sha, _ := gitRun(fw, "rev-parse", "HEAD")
		_, err := r.s.execErr("UPDATE items SET merged_sha=? WHERE id=?", sha, it.ID)
		if r.storeErr(it, "merge", err) {
			return
		}
		r.log("%s squashed into factory: %s %s", tag(it), sha[:8], subject)
	}
	removeWorktree(r.root, wt)
	gitRun(r.root, "branch", "-D", branchName(it))
	if _, err := r.s.execErr("UPDATE items SET slot=0 WHERE id=?", it.ID); r.storeErr(it, "merge", err) {
		return
	}
	merged, err := r.reload(it)
	if r.storeErr(it, "merge", err) {
		return
	}
	if r.storeErr(it, "merge", r.s.setStatusErr(merged, "merged", "")) {
		return
	}
	r.mu.Lock()
	_, cost, mins := itemUsage(r.s, it.ID, now())
	r.merged = append(r.merged, fmt.Sprintf("%s %s: %s | %.0fm $%.2f", fid(it.ID), kindScope(it), it.Title, mins, cost))
	r.mu.Unlock()
}

// stageHistory writes the item's history (as merged) and the project history
// into the integration worktree fw and stages them for the squash commit.
// Failures only warn: the merge still commits the code.
func (r *runner) stageHistory(it Item, fw string) {
	h, err := r.reload(it)
	if r.storeErr(it, "merge", err) {
		return
	}
	h.Status = "merged"
	err = historyWriteItem(r.s, h, fw)
	if err == nil {
		err = historyWriteProject(r.s, fw)
	}
	if err != nil {
		r.log("%s warning: history not written: %v", tag(it), err)
		return
	}
	// -f: a repo .gitignore may ignore .factory/ as a whole, and an exclude rule can't re-include it.
	if out, ok := gitRun(fw, "add", "-f", "--", ".factory/history"); !ok {
		r.log("%s warning: history not staged: %s", tag(it), firstLine(out))
	}
}

// itemUsage sums an item's agent runs: count, cost, and wall minutes from the first run's start to end.
func itemUsage(s *Store, itemID int, end float64) (int, float64, float64) {
	var runs int
	var cost, start float64
	if s.db.QueryRow("SELECT count(*), COALESCE(sum(cost_usd),0), COALESCE(min(ts-secs),0) FROM agent_runs WHERE item_id=?", itemID).
		Scan(&runs, &cost, &start) != nil || runs == 0 {
		return 0, 0, 0
	}
	return runs, cost, max(0, end-start) / 60
}

func (r *runner) mergeMessage(it Item) (string, string) {
	subject := kindScope(it) + ": " + it.Title
	body := strings.TrimSpace(r.s.getDoc("merge-msg", it.ID, 0))
	if body == "" {
		var lines []string
		ts, err := r.s.tasksErr(it) // on error the empty task list still leaves a working subject
		if err != nil {
			r.storeErr(it, "merge", err)
		}
		for _, t := range ts {
			lines = append(lines, fmt.Sprintf("- T%d %s", t.N, t.Title))
		}
		body = strings.Join(lines, "\n")
	}
	return subject, body + fmt.Sprintf("\n\nFactory-Item: %s", fid(it.ID))
}
