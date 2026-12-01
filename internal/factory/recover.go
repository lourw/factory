package factory

import (
	"fmt"
	"strconv"
	"strings"

	"factory/internal/tui"
)

// ---------------------------------------------------------------- recovery & summary

// recover repairs state left by an interrupted run: aborted rebases/merges, stray squashes, missing worktrees.
func (r *runner) recover() {
	if err := r.s.clearRunningJobsErr(); r.storeErr(Item{}, "recover", err) {
		return
	}
	ids, err := r.s.agentSessionsErr()
	if r.storeErr(Item{}, "recover", err) {
		return
	}
	if len(ids) > 0 {
		for _, id := range ids {
			r.deleteSession(id)
		}
		r.log("recover: deleted %d leftover agent session(s)", len(ids))
	}
	its, err := r.s.itemsWithStatusErr(inFlight)
	if r.storeErr(Item{}, "recover", err) {
		return
	}
	for _, it := range its {
		if it.Slot == 0 { // from an older factory version: move into a slot
			legacy := featureWorktree(r.s, it)
			slot, err := r.freeSlot()
			if r.storeErr(it, "find free slot", err) {
				continue
			}
			if _, err := r.s.execErr("UPDATE items SET slot=? WHERE id=?", slot, it.ID); r.storeErr(it, "recover", err) {
				continue
			}
			reloaded, err := r.s.itemErr(strconv.Itoa(it.ID))
			if r.storeErr(it, "recover", err) {
				continue
			}
			it = reloaded
			if dirExists(legacy) {
				gitRun(r.root, "worktree", "move", legacy, slotPath(r.s, slot))
			}
			r.log("recover: %s moved into slot %d", tag(it), slot)
		}
		wt := featureWorktree(r.s, it)
		if it.Status == "merging" && it.MergedSha != "" {
			continue
		}
		if !dirExists(wt) {
			if branchExists(r.root, branchName(it)) {
				gitRun(r.root, "worktree", "prune")
				gitRun(r.root, "worktree", "add", "-q", wt, branchName(it))
				r.log("recover: %s recreated worktree", tag(it))
			} else {
				if _, err := r.s.execErr("UPDATE tasks SET status='todo', sha='', fixes=0 WHERE item_id=?", it.ID); r.storeErr(it, "recover", err) {
					continue
				}
				if _, err := r.s.execErr("UPDATE items SET slot=0 WHERE id=?", it.ID); r.storeErr(it, "recover", err) {
					continue
				}
				if err := r.s.setStatusErr(it, "ready", "worktree and branch missing; restarting"); r.storeErr(it, "recover", err) {
					continue
				}
				r.log("recover: %s worktree and branch missing; back to ready", tag(it))
			}
			continue
		}
		if mergeInProgress(wt) {
			gitRun(wt, "merge", "--abort")
			r.log("recover: %s aborted an interrupted merge", tag(it))
		}
	}
}

func (r *runner) summary() {
	r.log("%s", st(tui.Bold, "== summary"))
	if len(r.merged) > 0 {
		r.log("%s", st(tui.Green, fmt.Sprintf("merged (%d):", len(r.merged))))
		for _, m := range r.merged {
			r.log("  %s", st(tui.Green, m))
		}
	} else {
		r.log("merged: none this run")
	}
	if len(r.planned) > 0 {
		r.log("planned (%d):", len(r.planned))
		for _, p := range r.planned {
			r.log("  %s", p)
		}
	}
	if len(r.decided) > 0 {
		r.log("decided for you (%d), check them in the spec:", len(r.decided))
		for _, d := range r.decided {
			r.log("  %s", d)
		}
	}
	var needs []Item
	backlog, err := r.s.itemsWithStatusErr([]string{"backlog"})
	if err != nil {
		r.log("summary: %v", err)
	} else {
		for _, it := range backlog {
			if strings.HasPrefix(it.ParkReason, "planner:") {
				needs = append(needs, it)
			}
		}
	}
	if len(needs) > 0 {
		r.log("needs you (%d), edit the spec then `factory set <id> --replan`:", len(needs))
		for _, it := range needs {
			r.log("  %s %s: %s", fid(it.ID), it.Title, strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "planner:")))
		}
	}
	var you []Item
	youBacklog, err := r.s.itemsWithStatusErr([]string{"backlog"})
	if err != nil {
		r.log("summary: %v", err)
	} else {
		for _, it := range youBacklog {
			if isNeedsYou(it) {
				you = append(you, it)
			}
		}
	}
	if len(you) > 0 {
		r.log("%s", st(tui.Red, fmt.Sprintf("needs you (%d):", len(you))))
		for _, it := range you {
			r.log("  %s", st(tui.Red, fmt.Sprintf("%s %s: %s, %s", fid(it.ID), kindScope(it), it.Title, orDash(it.ParkReason))))
		}
	}
	var waiting []Item
	ready, err := r.s.itemsWithStatusErr([]string{"ready"})
	if err != nil {
		r.log("summary: %v", err)
	} else {
		for _, it := range ready {
			if waitingNote(r.s, it) != "" {
				waiting = append(waiting, it)
			}
		}
	}
	if len(waiting) > 0 {
		r.log("waiting (%d):", len(waiting))
		for _, it := range waiting {
			r.log("  %s %s: %s", fid(it.ID), it.Title, waitingNote(r.s, it))
		}
	}
	counts := map[string]int{}
	all, err := r.s.itemsWithStatusErr([]string{"backlog", "ready", "building", "judging", "merging"})
	if err != nil {
		r.log("summary: %v", err)
	} else {
		for _, it := range all {
			counts[it.Status]++
		}
		r.log("remaining: ready=%d building=%d judging=%d merging=%d backlog=%d",
			counts["ready"], counts["building"], counts["judging"], counts["merging"], counts["backlog"])
	}
	if len(r.held) > 0 {
		r.log("%s", st(tui.Yellow, fmt.Sprintf("held (%d), stale packets; refresh with the factory-feature skill or rerun without --stale=hold:", len(r.held))))
		for id, reason := range r.held {
			r.log("  %s %s", fid(id), reason)
		}
	}
	if r.mergePaused != "" {
		r.log("%s", st(tui.Yellow, "merging is paused: "+r.mergePaused))
	}
	if n := r.s.factoryConflict(); n != "" {
		r.log("%s", st(tui.Yellow, "needs you: "+n+"; rebase factory onto main (or let the next run retry) before `factory land`"))
	}
	if r.stopping.Load() {
		r.log("%s", st(tui.Bold, "stopped early; run `factory run` again to resume"))
	} else if len(r.merged) > 0 {
		r.log("%s", st(tui.Bold, "next: review the `factory` branch, then `factory land`"))
	}
}
