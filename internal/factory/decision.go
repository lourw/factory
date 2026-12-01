package factory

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
func (r *runner) apply(it Item, d decision) *action {
	if d.reset != "" {
		wt := featureWorktree(r.s, it)
		gitRun(wt, "reset", "-q", "--hard", d.reset)
		gitRun(wt, "clean", "-fdq")
		r.s.exec("UPDATE items SET rerun_from='' WHERE id=?", it.ID)
		r.log("%s rerun: worktree reset to %s", tag(it), d.reset[:min(8, len(d.reset))])
	}
	if d.judging {
		r.s.setStatus(it, "judging", "all tasks verified")
		it = r.reload(it)
	}
	if d.fixRefs != 0 {
		for _, res := range r.s.checkTask(it.ID, d.fixRefs, true) {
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
			r.s.exec("UPDATE tasks SET status='blocked' WHERE item_id=? AND n=?", it.ID, d.block)
		} else {
			r.block(r.reload(it), Task{N: d.block}, d.blockNote)
		}
	}
	if d.park != "" {
		r.s.needsYou(it, d.park)
		r.log("%s needs you: %s", tag(it), d.park)
	}
	return d.job
}
