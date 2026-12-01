package factory

import (
	"fmt"
	"strings"
)

// decision is what an in-flight item needs next. nextAction and staleGate compute it
// without side effects; apply performs it (live loop); dryRun prints label.
type decision struct {
	label     string  // what dry run prints ("" prints "-")
	job       *action // job to launch, or nil
	reset     string  // rerun base: hard-reset the worktree to it and clear rerun_from first
	judging   bool    // move the item to judging first
	fixRefs   int     // task whose shifted packet refs get remapped (0: none)
	unhold    bool    // forget a --stale=hold hold
	hold      string  // --stale=hold: hold the item with this reason
	block     int     // task to mark blocked, packet still stale after refresh (0: none)
	blockNote string  // reason for block: task note, event and blocked log; "" = plain status update
	park      string  // needs-you reason: park the item with this reason
}

// apply performs a decision and returns the job to launch. Live loop only: dryRun just prints
// d.label. Each field reproduces exactly what the pre-pure staleGate/nextAction did in place.
// A store error aborts the apply; the caller logs it with storeErr and skips the item.
func (r *runner) apply(it Item, d decision) (*action, error) {
	if d.reset != "" {
		wt := featureWorktree(r.s, it)
		gitRun(wt, "reset", "-q", "--hard", d.reset)
		gitRun(wt, "clean", "-fdq")
		if _, err := r.s.execErr("UPDATE items SET rerun_from='' WHERE id=?", it.ID); err != nil {
			return nil, err
		}
		r.log("%s rerun: worktree reset to %s", tag(it), d.reset[:min(8, len(d.reset))])
	}
	if d.judging {
		if err := r.s.setStatusErr(it, "judging", "all tasks verified"); err != nil {
			return nil, err
		}
		var err error
		it, err = r.reload(it)
		if err != nil {
			return nil, err
		}
	}
	if d.fixRefs != 0 {
		results, err := r.s.checkTaskErr(it.ID, d.fixRefs, true)
		if err != nil {
			return nil, err
		}
		for _, res := range results {
			if res.State == "shifted" {
				r.log("%s T%d packet ref auto-fixed: %s", tag(it), d.fixRefs, res.Detail)
			}
		}
	}
	if d.unhold {
		delete(r.held, it.ID)
	}
	if d.hold != "" {
		if r.held[it.ID] == "" {
			r.log("%s held: %s", tag(it), d.hold)
		}
		r.held[it.ID] = d.hold
	}
	if d.block != 0 {
		if d.blockNote == "" {
			if _, err := r.s.execErr("UPDATE tasks SET status='blocked' WHERE item_id=? AND n=?", it.ID, d.block); err != nil {
				return nil, err
			}
		} else {
			re, err := r.reload(it)
			if err != nil {
				return nil, err
			}
			r.block(re, Task{N: d.block}, d.blockNote)
		}
	}
	if d.park != "" {
		if err := r.s.needsYouErr(it, d.park); err != nil {
			return nil, err
		}
		r.log("%s needs you: %s", tag(it), d.park)
	}
	return d.job, nil
}

// missingPackets lists todo tasks without a task packet, as "T<n>".
func missingPackets(s *Store, it Item, ts []Task) []string {
	var missing []string
	for _, t := range ts {
		if t.Status == "todo" && s.getDoc("task", it.ID, t.N) == "" {
			missing = append(missing, fmt.Sprintf("T%d", t.N))
		}
	}
	return missing
}

// nextAction decides what an in-flight feature needs next. It is pure: it only computes
// a decision; apply performs it (live loop) and dryRun prints label.
func (r *runner) nextAction(it Item) (decision, error) {
	ts, err := r.s.tasksErr(it)
	if err != nil {
		return decision{}, err
	}
	var d decision
	switch it.Status {
	case "building":
		d.reset = r.s.rerunFrom(it.ID)
		if allVerified(ts) {
			d.judging = true
			d.label = "judge"
			d.job = &action{prio: 0, it: it, label: d.label, fn: func() { r.judgeJob(it) }}
			return d, nil
		}
		missing := missingPackets(r.s, it, ts)
		if len(missing) > 0 {
			d.job = &action{prio: 0, it: it, label: "plan " + strings.Join(missing, ","), fn: func() { r.planJob(it) }}
			d.label = d.job.label
			return d, nil
		}
		for i := range ts {
			t := ts[i]
			if t.Status == "failed" {
				if t.Fixes >= 2 {
					d.block = t.N
					ts[i].Status = "blocked"
					continue
				}
				d.job = &action{prio: 2, it: it, label: fmt.Sprintf("fix T%d", t.N), fn: func() { r.buildJob(it, t, true) }}
				d.label = d.job.label
				return d, nil
			}
		}
		for _, t := range ts {
			if t.Status == "built" {
				t := t
				d.job = &action{prio: 1, it: it, label: fmt.Sprintf("verify T%d", t.N), fn: func() { r.verifyJob(it, t) }}
				d.label = d.job.label
				return d, nil
			}
		}
		if t := nextRunnable(ts, nil); t != nil {
			t := *t
			sd, err := r.staleGate(it, t)
			if err != nil {
				return decision{}, err
			}
			d.fixRefs, d.unhold, d.hold = sd.fixRefs, sd.unhold, sd.hold
			if sd.block != 0 {
				d.block, d.blockNote = sd.block, sd.blockNote
			}
			if sd.label != "" {
				d.job, d.label = sd.job, sd.label
				return d, nil
			}
			d.job = &action{prio: 2, it: it, label: fmt.Sprintf("build T%d", t.N), fn: func() { r.buildJob(it, t, false) }}
			d.label = d.job.label
			return d, nil
		}
		for _, t := range ts {
			if t.Status == "blocked" {
				if it.Rescopes >= maxRescopes {
					d.park = fmt.Sprintf("T%d still blocked after %d rescopes: %s", t.N, it.Rescopes, orDash(t.Note))
					d.label = "needs you: " + d.park
					return d, nil
				}
				d.job = &action{prio: 0, it: it, label: "rescope", fn: func() { r.rescopeJob(it) }}
				d.label = d.job.label
				return d, nil
			}
		}
		if len(ts) == 0 {
			d.park = "no tasks"
		} else {
			d.park = "no runnable task (dependency cycle?)"
		}
		d.label = "needs you: " + d.park
		return d, nil
	case "judging":
		d.job = &action{prio: 0, it: it, label: "judge", fn: func() { r.judgeJob(it) }}
		d.label = d.job.label
		return d, nil
	case "merging":
		r.mu.Lock()
		paused := r.mergePaused
		r.mu.Unlock()
		if paused != "" {
			return d, nil
		}
		d.job = &action{prio: 0, it: it, label: "merge", fn: func() { r.mergeJob(it) }}
		d.label = d.job.label
		return d, nil
	}
	return d, nil
}

// staleGate checks a task's packet refs right before its builder launches. It is pure: it
// classifies the refs and returns what to do (remap shifted refs, refresh or hold broken ones
// with --stale=hold); apply performs it and dryRun prints label.
func (r *runner) staleGate(it Item, t Task) (decision, error) {
	results, err := r.s.checkTaskErr(it.ID, t.N, false)
	if err != nil {
		return decision{}, err
	}
	var d decision
	for _, res := range results {
		if res.State == "shifted" {
			d.fixRefs = t.N
		}
	}
	bad := needsModel(results)
	if len(bad) == 0 {
		d.unhold = true
		return d, nil
	}
	var refs []string
	for _, b := range bad {
		refs = append(refs, b.State+" "+b.Ref.Raw)
	}
	reason := fmt.Sprintf("T%d packet stale: %s", t.N, strings.Join(refs, ", "))
	d.label = "stale: " + reason
	if r.staleMode == "hold" {
		d.hold = reason
		return d, nil
	}
	key := fmt.Sprintf("%d:%d", it.ID, t.N)
	if r.wasRefreshed(key) {
		d.block = t.N
		d.blockNote = reason + " (still stale after refresh)"
		return d, nil
	}
	d.job = &action{prio: 0, it: it, label: fmt.Sprintf("refresh T%d", t.N), fn: func() { r.refreshJob(it, t, key) }}
	return d, nil
}
