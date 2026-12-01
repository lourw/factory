package factory

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// ---------------------------------------------------------------- scheduling

// inFlightCount counts items that hold a slot: in-flight features plus a running backlog
// planning or retro job. Every agent job belongs to one of them, so keeping this under --slots
// caps concurrent agents too.
func (r *runner) inFlightCount() int {
	its, err := r.s.itemsWithStatusErr(inFlight)
	if r.storeErr(Item{}, "list in-flight", err) {
		return r.slots // store down: treat the board as full so nothing gets launched
	}
	n := len(its)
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
	its, err := r.s.itemsWithStatusErr([]string{"ready"})
	if r.storeErr(Item{}, "list ready", err) {
		return
	}
	for _, it := range its {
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
func (r *runner) freeSlot() (int, error) {
	its, err := r.s.itemsWithStatusErr(inFlight)
	if err != nil {
		return 0, err
	}
	used := map[int]bool{}
	for _, it := range its {
		used[it.Slot] = true
	}
	n := 1
	for used[n] {
		n++
	}
	return n, nil
}

// startFeature gives a ready feature a slot and (re)creates its worktree at that slot's fixed path:
// from its parked worktree, its existing branch, or a new branch off the factory tip.
func (r *runner) startFeature(it Item) bool {
	slot, err := r.freeSlot()
	if r.storeErr(it, "find free slot", err) {
		return false
	}
	wt := slotPath(r.s, slot)
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); r.storeErr(it, "slots dir", err) {
		return false
	}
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
		if r.storeErr(it, "needs you", r.s.needsYouErr(it, "couldn't create worktree: "+firstLine(out))) {
			return false
		}
		r.log("%s needs you: couldn't create worktree", tag(it))
		return false
	}
	base, _ := gitRun(wt, "rev-parse", "HEAD")
	_, err = r.s.execErr("UPDATE items SET base=?, slot=? WHERE id=?", base, slot, it.ID)
	if r.storeErr(it, "save slot", err) {
		return false
	}
	it, err = r.reload(it)
	if r.storeErr(it, "reload", err) {
		return false
	}
	ok, summary, err := runSetup(r.s, wt, it.ID)
	if r.storeErr(it, "gate", err) {
		return false
	}
	if !ok {
		if r.storeErr(it, "needs you", r.s.needsYouErr(it, "setup failed")) {
			return false
		}
		r.log("%s needs you: setup failed\n%s", tag(it), summary)
		return false
	}
	if r.storeErr(it, "mark building", r.s.setStatusErr(it, "building", "")) {
		return false
	}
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
	served, err := serveLandRequest(r.s, func(logf func(string, ...any)) error {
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
	r.storeErr(retroItem, "serve land request", err)
	return served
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
	its, err := r.s.itemsWithStatusErr(inFlight)
	if r.storeErr(Item{}, "list in-flight", err) {
		return
	}
	clean := true
	for _, it := range its {
		if _, busy := r.running[it.ID]; busy {
			continue
		}
		if r.crashedOut(it.ID) {
			continue
		}
		d, err := r.nextAction(it)
		if r.storeErr(it, "decide", err) {
			clean = false
			continue
		}
		a, err := r.apply(it, d)
		if r.storeErr(it, "apply", err) {
			clean = false
			continue
		}
		if a != nil {
			acts = append(acts, *a)
		}
	}
	if clean {
		r.storeOK()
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
