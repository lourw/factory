package factory

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------- scheduling

// inFlightCount counts items that hold a slot: in-flight features plus a running backlog
// planning or retro job. Every agent job belongs to one of them, so keeping this under --slots
// caps concurrent agents too.
func (r *runner) inFlightCount() int {
	n := len(r.s.itemsWithStatus(inFlight))
	for _, l := range r.running {
		if l == "plan backlog" || l == "retro" {
			n++
		}
	}
	return n
}

// activate moves ready features into building (worktree + setup) while under --slots.
func (r *runner) activate() {
	r.readyPlanned(false)
	for _, it := range r.s.itemsWithStatus([]string{"ready"}) {
		if !r.startable(it) {
			continue
		}
		if r.inFlightCount() >= r.slots {
			return
		}
		r.startFeature(it)
	}
}

// freeSlot returns the lowest slot number 1..--slots not held by an in-flight item.
func (r *runner) freeSlot() int {
	used := map[int]bool{}
	for _, it := range r.s.itemsWithStatus(inFlight) {
		used[it.Slot] = true
	}
	n := 1
	for used[n] {
		n++
	}
	return n
}

// startFeature gives a ready feature a slot and (re)creates its worktree at that slot's fixed path:
// from its parked worktree, its existing branch, or a new branch off the factory tip.
func (r *runner) startFeature(it Item) bool {
	slot := r.freeSlot()
	wt := slotPath(r.s, slot)
	check(os.MkdirAll(filepath.Dir(wt), 0o755))
	if dirExists(wt) { // leftover from a crash or an earlier occupant
		removeWorktree(r.root, wt)
	}
	gitRun(r.root, "worktree", "prune")
	var out string
	var ok bool
	switch parked := parkedPath(r.s, it); {
	case dirExists(parked):
		out, ok = gitRun(r.root, "worktree", "move", parked, wt)
	case branchExists(r.root, branchName(it)):
		out, ok = gitRun(r.root, "worktree", "add", "-q", wt, branchName(it))
	default:
		out, ok = gitRun(r.root, "worktree", "add", "-q", "-b", branchName(it), wt, integrationBranch)
	}
	if !ok {
		r.s.needsYou(it, "couldn't create worktree: "+firstLine(out))
		r.log("%s needs you: couldn't create worktree", tag(it))
		return false
	}
	base, _ := gitRun(wt, "rev-parse", "HEAD")
	r.s.exec("UPDATE items SET base=?, slot=? WHERE id=?", base, slot, it.ID)
	it = r.reload(it)
	if ok, summary := runSetup(r.s, wt, it.ID); !ok {
		r.s.needsYou(it, "setup failed")
		r.log("%s needs you: setup failed\n%s", tag(it), summary)
		return false
	}
	r.s.setStatus(it, "building", "")
	r.log("%s started in slot %d (%s)", tag(it), slot, wt)
	return true
}

func (r *runner) mergeRunning() bool {
	for _, l := range r.running {
		if l == "merge" {
			return true
		}
	}
	return false
}

// maybeServeLand lands factory for a waiting `factory land` when no merge is running.
// Main goroutine only, so no merge can start while it runs. Never pushes.
func (r *runner) maybeServeLand() bool {
	if r.mergeRunning() {
		return false
	}
	return serveLandRequest(r.s, func(logf func(string, ...any)) error {
		both := func(f string, a ...any) {
			r.log("land: "+f, a...)
			logf(f, a...)
		}
		both("serving a land request")
		if !r.syncFactory(Item{}) {
			return errors.New("factory couldn't be rebased onto main; see the run log")
		}
		return landFactory(r.s, both)
	})
}

// runJob runs a job function, recovering die panics so one crashing job
// can't kill the whole run, and always reporting completion on r.done.
func (r *runner) runJob(it Item, label string, fn func()) {
	defer func() { r.done <- it.ID }()
	defer func() {
		if p := recover(); p != nil {
			msg := fmt.Sprint(p)
			if d, ok := p.(dieError); ok {
				msg = d.msg
			}
			r.log("%s %s: job crashed: %s", tag(it), label, msg)
			r.mu.Lock()
			r.crashes[it.ID]++
			n := r.crashes[it.ID]
			r.mu.Unlock()
			if n >= 2 {
				r.log("%s skipped for the rest of this run after %d job crashes", tag(it), n)
			}
		}
	}()
	fn()
}

// crashedOut reports whether an item has crashed twice this run and should
// no longer be launched.
func (r *runner) crashedOut(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.crashes[id] >= 2
}

// agentDied counts a job that ended without its return block. It returns true
// while the job should be retried, false once it has died maxAgentRetries times in a row.
func (r *runner) agentDied(it Item, label string) bool {
	key := fmt.Sprintf("%d:%s", it.ID, label)
	r.mu.Lock()
	n := r.deaths[key] + 1
	if n < maxAgentRetries {
		r.deaths[key] = n
		r.mu.Unlock()
		r.log("%s %s: agent died without a result; retry %d/%d", tag(it), label, n, maxAgentRetries-1)
		return true
	}
	delete(r.deaths, key)
	r.mu.Unlock()
	return false
}

// agentAnswered clears a job's consecutive-death count once it returns its block.
func (r *runner) agentAnswered(it Item, label string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.deaths, fmt.Sprintf("%d:%s", it.ID, label))
}

func (r *runner) launch() {
	var acts []action
	for _, it := range r.s.itemsWithStatus(inFlight) {
		if _, busy := r.running[it.ID]; busy {
			continue
		}
		if r.crashedOut(it.ID) {
			continue
		}
		if a := r.apply(it, r.nextAction(it)); a != nil {
			acts = append(acts, *a)
		}
	}
	if it, ok := r.groomCandidate(); ok && !r.crashedOut(it.ID) {
		acts = append(acts, action{prio: 3, it: it, label: "plan backlog", fn: func() { r.groomJob(it) }})
	}
	if r.retroCandidate() {
		acts = append(acts, action{prio: 4, it: retroItem, label: "retro", fn: r.retroJob})
	}
	sort.SliceStable(acts, func(i, j int) bool {
		if acts[i].prio != acts[j].prio {
			return acts[i].prio < acts[j].prio
		}
		if acts[i].it.Priority != acts[j].it.Priority {
			return acts[i].it.Priority < acts[j].it.Priority
		}
		return acts[i].it.ID < acts[j].it.ID
	})
	for _, a := range acts {
		if len(r.running) >= r.slots {
			return
		}
		if a.label == "merge" && r.mergeRunning() {
			continue
		}
		r.running[a.it.ID] = a.label
		r.started[a.it.ID] = time.Now()
		r.runTag[a.it.ID] = tag(a.it)
		if a.label == "plan backlog" {
			r.groomed[a.it.ID] = true
		}
		if a.label == "retro" {
			r.retroDone = true
		}
		go r.runJob(a.it, a.label, a.fn)
	}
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
func (r *runner) nextAction(it Item) decision {
	ts := r.s.tasks(it)
	var d decision
	switch it.Status {
	case "building":
		d.reset = r.s.rerunFrom(it.ID)
		if allVerified(ts) {
			d.judging = true
			d.label = "judge"
			d.job = &action{prio: 0, it: it, label: d.label, fn: func() { r.judgeJob(it) }}
			return d
		}
		missing := missingPackets(r.s, it, ts)
		if len(missing) > 0 {
			d.job = &action{prio: 0, it: it, label: "plan " + strings.Join(missing, ","), fn: func() { r.planJob(it) }}
			d.label = d.job.label
			return d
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
				return d
			}
		}
		for _, t := range ts {
			if t.Status == "built" {
				t := t
				d.job = &action{prio: 1, it: it, label: fmt.Sprintf("verify T%d", t.N), fn: func() { r.verifyJob(it, t) }}
				d.label = d.job.label
				return d
			}
		}
		if t := nextRunnable(ts, nil); t != nil {
			t := *t
			sd := r.staleGate(it, t)
			d.fixRefs, d.unhold, d.hold = sd.fixRefs, sd.unhold, sd.hold
			if sd.block != 0 {
				d.block, d.blockNote = sd.block, sd.blockNote
			}
			if sd.label != "" {
				d.job, d.label = sd.job, sd.label
				return d
			}
			d.job = &action{prio: 2, it: it, label: fmt.Sprintf("build T%d", t.N), fn: func() { r.buildJob(it, t, false) }}
			d.label = d.job.label
			return d
		}
		for _, t := range ts {
			if t.Status == "blocked" {
				if it.Rescopes >= maxRescopes {
					d.park = fmt.Sprintf("T%d still blocked after %d rescopes: %s", t.N, it.Rescopes, orDash(t.Note))
					d.label = "needs you: " + d.park
					return d
				}
				d.job = &action{prio: 0, it: it, label: "rescope", fn: func() { r.rescopeJob(it) }}
				d.label = d.job.label
				return d
			}
		}
		if len(ts) == 0 {
			d.park = "no tasks"
		} else {
			d.park = "no runnable task (dependency cycle?)"
		}
		d.label = "needs you: " + d.park
		return d
	case "judging":
		d.job = &action{prio: 0, it: it, label: "judge", fn: func() { r.judgeJob(it) }}
		d.label = d.job.label
		return d
	case "merging":
		r.mu.Lock()
		paused := r.mergePaused
		r.mu.Unlock()
		if paused != "" {
			return d
		}
		d.job = &action{prio: 0, it: it, label: "merge", fn: func() { r.mergeJob(it) }}
		d.label = d.job.label
		return d
	}
	return d
}

// staleGate checks a task's packet refs right before its builder launches. It is pure: it
// classifies the refs and returns what to do (remap shifted refs, refresh or hold broken ones
// with --stale=hold); apply performs it and dryRun prints label.
func (r *runner) staleGate(it Item, t Task) decision {
	results := r.s.checkTask(it.ID, t.N, false)
	var d decision
	for _, res := range results {
		if res.State == "shifted" {
			d.fixRefs = t.N
		}
	}
	bad := needsModel(results)
	if len(bad) == 0 {
		d.unhold = true
		return d
	}
	var refs []string
	for _, b := range bad {
		refs = append(refs, b.State+" "+b.Ref.Raw)
	}
	reason := fmt.Sprintf("T%d packet stale: %s", t.N, strings.Join(refs, ", "))
	d.label = "stale: " + reason
	if r.staleMode == "hold" {
		d.hold = reason
		return d
	}
	key := fmt.Sprintf("%d:%d", it.ID, t.N)
	if r.wasRefreshed(key) {
		d.block = t.N
		d.blockNote = reason + " (still stale after refresh)"
		return d
	}
	d.job = &action{prio: 0, it: it, label: fmt.Sprintf("refresh T%d", t.N), fn: func() { r.refreshJob(it, t, key) }}
	return d
}

// markRefreshed records that key ("item:task") got a refresh job this run.
// Job goroutines call it, so it holds r.mu.
func (r *runner) markRefreshed(key string) {
	r.mu.Lock()
	r.refreshed[key] = true
	r.mu.Unlock()
}

// wasRefreshed reports whether key was refreshed this run.
func (r *runner) wasRefreshed(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refreshed[key]
}
