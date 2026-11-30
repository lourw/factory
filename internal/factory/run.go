package factory

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"factory/internal/tui"
)

const defaultAgentCmd = "opencode run --agent {agent} --auto --archived --session {session} --title {title} {message}"

// maxAgentRetries is how many times in a row the same job may die without its
// return block before the runner gives up on it.
const maxAgentRetries = 3

// newSessionID returns a fresh opencode session id: "ses_" plus 26 random alphanumerics.
func newSessionID() string {
	const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	b := make([]byte, 26)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			panic(err)
		}
		b[i] = chars[n.Int64()]
	}
	return "ses_" + string(b)
}

var retroItem = Item{Slug: "retro", Title: "retro"} // id 0: the retro job's key in runner maps

type runner struct {
	s         *Store
	root      string
	slots     int // max concurrent agents, and so max features in flight
	exeDir    string
	factoryWT string

	exePath         string    // resolved path of this executable (for version checks and re-exec)
	version         string    // selfVersion() at start
	exeMod          time.Time // mtime of exePath at start (catches +dirty rebuilds)
	reloadTo        string    // newly installed version to re-exec into after draining
	reloadOffLogged bool      // "reload off" logged once

	mu          sync.Mutex
	logFile     *os.File
	live        *tui.Live // non-nil when stdout is styled
	procs       map[*exec.Cmd]bool
	mergePaused string
	merged      []string
	planned     []string       // backlog items the overseer readied this run
	decided     []string       // "NNN: DECIDED ..." lines from items readied by backlog planning this run
	groomed     map[int]bool   // backlog items groomed this run
	retroDone   bool           // retro job launched this run
	crashes     map[int]int    // item id → job crashes this run (guarded by mu)
	deaths      map[string]int // "item:label" → consecutive deaths this run (guarded by mu)

	staleMode string
	backend   string          // opencode | claude
	held      map[int]string  // item id → reason (stale packets, --stale=hold) (main goroutine only)
	refreshed map[string]bool // "item:task" refreshed once this run; guarded by mu (refreshJob writes from a job goroutine)

	running  map[int]string    // item id → job label (main goroutine only)
	started  map[int]time.Time // item id → job start (main goroutine only)
	runTag   map[int]string    // item id → tag(it) (main goroutine only)
	done     chan int
	stopping atomic.Bool
	killed   atomic.Bool

	rebaseGaveUp atomic.Bool // an unresolved rebase onto main this run; don't retry
}

type action struct {
	prio  int // 0 overseer/merge, 1 verifier, 2 builder, 3 plan backlog, 4 retro
	it    Item
	label string
	fn    func()
}

func newRunner(s *Store, slots int) *runner {
	exe, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	r := &runner{s: s, root: s.root, slots: slots, exeDir: filepath.Dir(exe), exePath: exe, version: selfVersion(),
		procs: map[*exec.Cmd]bool{}, running: map[int]string{}, started: map[int]time.Time{}, runTag: map[int]string{}, done: make(chan int, 16),
		staleMode: "refresh", held: map[int]string{}, refreshed: map[string]bool{}, groomed: map[int]bool{}, crashes: map[int]int{}, deaths: map[string]int{}}
	if fi, err := os.Stat(exe); err == nil {
		r.exeMod = fi.ModTime()
	}
	return r
}

// installedVersion reports the version at r.exePath when the binary there is no
// longer the one this process started as: a different version, or a rebuild of
// the same +dirty revision (its mtime changed). Clean rebuilds of the same
// revision are indistinguishable and never trigger.
func (r *runner) installedVersion() (string, bool) {
	v, err := fileVersion(r.exePath)
	if err != nil {
		return "", false
	}
	if v != r.version {
		return v, true
	}
	if strings.HasSuffix(v, "+dirty") {
		if fi, err := os.Stat(r.exePath); err == nil && !fi.ModTime().Equal(r.exeMod) {
			return v + " (rebuilt)", true
		}
	}
	return "", false
}

// tagRe matches "[NNN slug]" job tags in run log lines.
var tagRe = regexp.MustCompile(`\[\d{3} [^\]]+\]`)

func (r *runner) log(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	ts := time.Now().Format("15:04:05")
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.live != nil {
		r.live.Log(st(tui.Gray, ts) + " " + tagRe.ReplaceAllStringFunc(msg, func(m string) string { return st(tui.Cyan, m) }))
	} else {
		fmt.Println(ts + " " + msg)
	}
	if r.logFile != nil {
		fmt.Fprintln(r.logFile, tui.Strip(ts+" "+msg))
	}
}

func tag(it Item) string { return fmt.Sprintf("[%s %s]", fid(it.ID), it.Slug) }

// fids formats ids as "004, 006".
func fids(ids []int) string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = fid(id)
	}
	return strings.Join(out, ", ")
}

// startable reports whether every item it requires has merged.
func (r *runner) startable(it Item) bool { return len(r.s.unmetRequires(it)) == 0 }

func (r *runner) reload(it Item) Item { return r.s.item(strconv.Itoa(it.ID)) }

// ---------------------------------------------------------------- entry

// runStopSignals are the signals factory run treats as a stop request:
// the first stops launching and waits, a second kills running jobs.
// SIGHUP is included so closing the terminal stops gracefully.
var runStopSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}

func cmdRun(a Args) {
	s := cur()
	if m, ok := a.flag("main"); ok {
		s.setMeta("main_branch", m)
	}
	if _, ok := a.flag("features"); ok {
		die("--features was merged into --slots: one slot is one agent and one feature in flight")
	}
	r := newRunner(s, a.intFlag("slots", 2))
	defer r.stopOnDie()
	if m, ok := a.flag("stale"); ok {
		if m != "refresh" && m != "hold" {
			die("--stale must be refresh or hold")
		}
		r.staleMode = m
	}
	r.backend = s.cfg("backend", "opencode")
	if b, ok := a.flag("backend"); ok {
		if b != "opencode" && b != "claude" {
			die("--backend must be opencode or claude")
		}
		r.backend = b
	}
	if r.slots < 1 {
		die("--slots must be ≥ 1")
	}
	if a.Bools["dry-run"] {
		r.dryRun()
		return
	}
	if shouldDetach(a.Bools["foreground"], false, isTerminal(os.Stdout)) {
		detachRun(s)
		return
	}
	if v := r.runLoop(); v != "" {
		reexec(r.exePath)
	}
}

// runLoop runs the scheduling loop until nothing is in flight. It returns the
// version of a newly installed binary when the run drained to reload into it
// (and cmdRun re-execs); all per-run cleanup (log close, run lock, live UI,
// integration worktree, signals, ticker) runs before it returns.
func (r *runner) runLoop() (reloadTo string) {
	s := r.s
	check(os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755))
	lf, err := os.Create(filepath.Join(s.root, ".factory", "logs", "run-"+time.Now().Format("20060102-150405")+".log"))
	check(err)
	r.logFile = lf
	defer lf.Close()

	logPath, err := filepath.Abs(lf.Name())
	check(err)
	acquireRunLock(s.root, logPath)
	defer releaseRunLock(s.root)
	if styled {
		r.live = tui.NewLive(os.Stdout, termCols())
		defer r.live.Stop()
	}
	s.setMeta("run_slots", strconv.Itoa(r.slots))
	s.setMeta("run_started", strconv.FormatFloat(now(), 'f', 0, 64))
	r.log("run: version %s slots=%d main=%s", selfVersion(), r.slots, mainBranch(s))
	if n := gc(s, false, true); n > 0 {
		r.log("clean: removed %d stale worktree(s)", n)
	}
	r.factoryWT = ensureIntegration(s)
	defer teardownIntegration(s)
	r.recover()
	if r.syncFactory(Item{}) {
		r.log("factory is up to date with %s", mainBranch(s))
	}

	sigc := make(chan os.Signal, 2)
	signal.Notify(sigc, runStopSignals...)
	defer signal.Stop(sigc)
	t := time.NewTicker(time.Second)
	defer t.Stop()
	tick := t.C
	for {
		r.maybeServeLand()
		if !r.stopping.Load() {
			if r.reloadTo == "" {
				if v, ok := r.installedVersion(); ok {
					if s.cfg("reload", "on") == "off" {
						if !r.reloadOffLogged {
							r.reloadOffLogged = true
							r.log("factory %s → %s installed; reload off", r.version, v)
						}
					} else {
						r.reloadTo = v
						r.stopping.Store(true)
						r.log("factory %s → %s installed; reloading once %d running job(s) finish", r.version, v, len(r.running))
					}
				}
			}
			if !r.stopping.Load() {
				r.activate()
				r.launch()
			}
		}
		r.refresh()
		if len(r.running) == 0 {
			break
		}
		select {
		case id := <-r.done:
			delete(r.running, id)
			delete(r.started, id)
			delete(r.runTag, id)
		case <-tick:
		case <-sigc:
			if !r.stopping.Load() {
				r.stopping.Store(true)
				r.log("stopping: waiting for %d running job(s); Ctrl-C again to kill them", len(r.running))
			} else {
				r.killed.Store(true)
				r.log("killing %d running job(s)", len(r.running))
				r.killAll()
			}
		}
		r.refresh()
	}
	if r.live != nil {
		r.live.Set(nil)
	}
	if r.reloadTo != "" && !r.killed.Load() {
		r.log("reloading into %s", r.reloadTo)
		return r.reloadTo
	}
	r.summary()
	return ""
}

// execFn is the process-replacement syscall, a var so tests could stub it.
var execFn = syscall.Exec

// reexec replaces this process with the binary at path, same args and env.
func reexec(path string) {
	if err := execFn(path, os.Args, os.Environ()); err != nil {
		die("reload failed: %v", err)
	}
}

// fmtElapsed renders a job's running time compactly: 42s, 1m05s, 1h02m.
func fmtElapsed(d time.Duration) string {
	sec := int(d / time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", sec)
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", sec/60, sec%60)
	default:
		return fmt.Sprintf("%dh%02dm", sec/3600, sec/60%60)
	}
}

// statusLines renders the live status block: a summary line, then one line per running job.
func (r *runner) statusLines(now time.Time) []string {
	head := st(tui.Bold, fmt.Sprintf("%d/%d slots", len(r.running), r.slots)) +
		fmt.Sprintf(" · %d in flight · %d merged", r.inFlightCount(), len(r.merged))
	if r.reloadTo != "" {
		head = st(tui.Yellow, fmt.Sprintf("reloading into %s: waiting for %d job(s)", r.reloadTo, len(r.running)))
	} else if r.stopping.Load() {
		head = st(tui.Yellow, fmt.Sprintf("stopping: waiting for %d job(s)", len(r.running)))
	}
	ids := make([]int, 0, len(r.running))
	for id := range r.running {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	lines := []string{head}
	for _, id := range ids {
		lines = append(lines, "  "+st(tui.Cyan, r.runTag[id])+" "+r.running[id]+"  "+st(tui.Gray, fmtElapsed(now.Sub(r.started[id]))))
	}
	return lines
}

// refresh redraws the live status block (TTY only).
func (r *runner) refresh() {
	if r.live != nil {
		r.live.Set(r.statusLines(time.Now()))
	}
}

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
		if a := r.nextAction(it, false); a != nil {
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

// nextAction decides what an in-flight feature needs next. Unless dry, it applies
// synchronous transitions (judging, parking) and returns nil when no job is needed.
func (r *runner) nextAction(it Item, dry bool) *action {
	ts := r.s.tasks(it)
	needsYou := func(reason string) *action {
		if dry {
			return &action{label: "needs you: " + reason, it: it}
		}
		r.s.needsYou(it, reason)
		r.log("%s needs you: %s", tag(it), reason)
		return nil
	}
	switch it.Status {
	case "building":
		if rf := r.s.rerunFrom(it.ID); rf != "" && !dry {
			wt := featureWorktree(r.s, it)
			gitRun(wt, "reset", "-q", "--hard", rf)
			gitRun(wt, "clean", "-fdq")
			r.s.exec("UPDATE items SET rerun_from='' WHERE id=?", it.ID)
			r.log("%s rerun: worktree reset to %s", tag(it), rf[:min(8, len(rf))])
		}
		if allVerified(ts) {
			if dry {
				return &action{prio: 0, it: it, label: "judge"}
			}
			r.s.setStatus(it, "judging", "all tasks verified")
			return r.nextAction(r.reload(it), dry)
		}
		var missing []string
		for _, t := range ts {
			if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == "" {
				missing = append(missing, fmt.Sprintf("T%d", t.N))
			}
		}
		if len(missing) > 0 {
			return &action{prio: 0, it: it, label: "plan " + strings.Join(missing, ","), fn: func() { r.planJob(it) }}
		}
		for i := range ts {
			t := ts[i]
			if t.Status == "failed" {
				if t.Fixes >= 2 {
					if !dry {
						r.s.exec("UPDATE tasks SET status='blocked' WHERE item_id=? AND n=?", it.ID, t.N)
					}
					ts[i].Status = "blocked"
					continue
				}
				return &action{prio: 2, it: it, label: fmt.Sprintf("fix T%d", t.N), fn: func() { r.buildJob(it, t, true) }}
			}
		}
		for _, t := range ts {
			if t.Status == "built" {
				t := t
				return &action{prio: 1, it: it, label: fmt.Sprintf("verify T%d", t.N), fn: func() { r.verifyJob(it, t) }}
			}
		}
		if t := nextRunnable(ts, nil); t != nil {
			t := *t
			if a := r.staleGate(it, t, dry); a != nil || r.held[it.ID] != "" {
				return a
			}
			return &action{prio: 2, it: it, label: fmt.Sprintf("build T%d", t.N), fn: func() { r.buildJob(it, t, false) }}
		}
		for _, t := range ts {
			if t.Status == "blocked" {
				if it.Rescopes >= maxRescopes {
					reason := fmt.Sprintf("T%d still blocked after %d rescopes: %s", t.N, it.Rescopes, orDash(t.Note))
					if dry {
						return &action{label: "needs you: " + reason, it: it}
					}
					r.s.needsYou(it, reason)
					r.log("%s needs you: %s", tag(it), reason)
					return nil
				}
				return &action{prio: 0, it: it, label: "rescope", fn: func() { r.rescopeJob(it) }}
			}
		}
		if len(ts) == 0 {
			return needsYou("no tasks")
		}
		return needsYou("no runnable task (dependency cycle?)")
	case "judging":
		return &action{prio: 0, it: it, label: "judge", fn: func() { r.judgeJob(it) }}
	case "merging":
		r.mu.Lock()
		paused := r.mergePaused
		r.mu.Unlock()
		if paused != "" {
			return nil
		}
		return &action{prio: 0, it: it, label: "merge", fn: func() { r.mergeJob(it) }}
	}
	return nil
}

// staleGate checks a task's packet refs right before its builder launches. Shifted refs are
// auto-remapped; broken ones trigger an overseer refresh job (or hold the feature with --stale=hold).
func (r *runner) staleGate(it Item, t Task, dry bool) *action {
	results := r.s.checkTask(it.ID, t.N, !dry)
	for _, res := range results {
		if res.State == "shifted" && !dry {
			r.log("%s T%d packet ref auto-fixed: %s", tag(it), t.N, res.Detail)
		}
	}
	bad := needsModel(results)
	if len(bad) == 0 {
		delete(r.held, it.ID)
		return nil
	}
	var refs []string
	for _, b := range bad {
		refs = append(refs, b.State+" "+b.Ref.Raw)
	}
	reason := fmt.Sprintf("T%d packet stale: %s", t.N, strings.Join(refs, ", "))
	if dry {
		return &action{label: "stale: " + reason, it: it}
	}
	if r.staleMode == "hold" {
		if r.held[it.ID] == "" {
			r.log("%s held: %s", tag(it), reason)
		}
		r.held[it.ID] = reason
		return nil
	}
	key := fmt.Sprintf("%d:%d", it.ID, t.N)
	if r.wasRefreshed(key) {
		r.block(r.reload(it), t, reason+" (still stale after refresh)")
		return nil
	}
	return &action{prio: 0, it: it, label: fmt.Sprintf("refresh T%d", t.N), fn: func() { r.refreshJob(it, t, key) }}
}

func (r *runner) refreshJob(it Item, t Task, key string) {
	out, alive := r.agent("factory-overseer", it, fmt.Sprintf("refresh T%d", t.N), fmt.Sprintf("refresh %d T%d", it.ID, t.N), featureWorktree(r.s, it))
	if !alive {
		return
	}
	r.markRefreshed(key)
	if d := firstWord(out["DECISION"]); d == "park" || d == "needs-human" {
		r.block(r.reload(it), t, fmt.Sprintf("T%d refresh: %s", t.N, orDash(out["REASON"])))
		return
	}
	r.log("%s T%d packet refreshed", tag(it), t.N)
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

func (r *runner) dryRun() {
	fmt.Printf("dry run: slots=%d\n", r.slots)
	inflight := r.s.itemsWithStatus(inFlight)
	for _, it := range inflight {
		a := r.nextAction(it, true)
		label := "-"
		if a != nil {
			label = a.label
		}
		fmt.Printf("  %s %-9s next: %s\n", tag(it), it.Status, label)
	}
	free := r.slots - len(inflight)
	r.readyPlanned(true)
	for _, it := range r.s.itemsWithStatus([]string{"ready"}) {
		if !r.startable(it) {
			fmt.Printf("  %s ready     waits on %s\n", tag(it), fids(r.s.unmetRequires(it)))
			continue
		}
		if free <= 0 {
			fmt.Printf("  %s ready     waits for a feature slot\n", tag(it))
			continue
		}
		free--
		fmt.Printf("  %s ready     would start (worktree + setup)\n", tag(it))
	}
	if it, ok := r.groomCandidate(); ok && free > 0 {
		fmt.Printf("  %s backlog   would plan (overseer)\n", tag(it))
	}
	if r.retroCandidate() && free > 0 {
		fmt.Printf("  %s   would run retro (overseer)\n", tag(retroItem))
	}
}

// groomCandidate picks the backlog item a free slot would plan: one at a time,
// highest priority first, skipping items with a planner note or already tried this run.
func (r *runner) groomCandidate() (Item, bool) {
	if r.s.cfg("plan_backlog", "on") == "off" || r.inFlightCount() >= r.slots {
		return Item{}, false
	}
	for _, l := range r.running {
		if l == "plan backlog" {
			return Item{}, false
		}
	}
	for _, it := range r.s.itemsWithStatus([]string{"backlog"}) {
		if _, busy := r.running[it.ID]; busy || it.ParkReason != "" || r.groomed[it.ID] {
			continue
		}
		return it, true
	}
	return Item{}, false
}

// retroCandidate reports whether a free slot should run the retro job: at most once per run,
// when retro_after (default 5, 0 off) items merged since the code map was saved.
func (r *runner) retroCandidate() bool {
	if r.retroDone || r.inFlightCount() >= r.slots {
		return false
	}
	n, err := strconv.Atoi(r.s.cfg("retro_after", "5"))
	if err != nil {
		n = 5
	}
	if n <= 0 {
		return false
	}
	ts := r.s.docUpdated("map", 0, 0)
	if ts == 0 {
		return false
	}
	return len(r.s.mergedSince(ts)) >= n
}

// readyWithoutPlanning readies a backlog item whose plan is already complete, so it needs no
// groom job. Unless dry, it first moves "Requires item NNN" spec lines into requires.
func (r *runner) readyWithoutPlanning(it Item, dry bool) bool {
	ids, rest := specRequires(r.s.getDoc("spec", it.ID, 0))
	if len(ids) > 0 && !dry {
		strs := make([]string, len(ids))
		for i, n := range ids {
			strs[i] = strconv.Itoa(n)
		}
		req, err := parseRequires(r.s, it.ID, it.Requires+","+strings.Join(strs, ","))
		if err == nil {
			r.s.exec("UPDATE items SET requires=?, updated=? WHERE id=?", req, now(), it.ID)
			r.s.putDoc("spec", rest, it.ID, 0)
			r.s.event(it.ID, "doc", "requires from spec: "+req, 0)
			it = r.reload(it)
		}
	}
	if len(readyProblems(r.s, it)) > 0 || r.s.staleCount(it) > 0 {
		return false
	}
	for _, t := range r.s.tasks(it) {
		if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == "" {
			return false
		}
	}
	if dry {
		return true
	}
	r.s.setStatus(it, "ready", "readied without planning")
	r.mu.Lock()
	r.planned = append(r.planned, fid(it.ID)+" "+it.Title)
	r.mu.Unlock()
	r.log("%s ready without planning (%d tasks)", tag(it), len(r.s.tasks(it)))
	return true
}

// readyPlanned readies every backlog item whose plan is complete (readyWithoutPlanning), or
// when dry prints them. Either way it marks them groomed so groomCandidate skips them.
func (r *runner) readyPlanned(dry bool) {
	if r.s.cfg("plan_backlog", "on") == "off" {
		return
	}
	for _, it := range r.s.itemsWithStatus([]string{"backlog"}) {
		if it.ParkReason != "" || r.groomed[it.ID] {
			continue
		}
		if _, busy := r.running[it.ID]; busy {
			continue
		}
		if r.readyWithoutPlanning(it, dry) {
			r.groomed[it.ID] = true
			if dry {
				fmt.Printf("  %s backlog   would ready (no planning)\n", tag(it))
			}
		}
	}
}

// ---------------------------------------------------------------- agents

var returnRe = regexp.MustCompile(`^[\s>*_` + "`" + `-]*(STATUS|TASK|NOTE|VERDICT|BLOCKING|TOP|DECISION|REASON)[*_` + "`" + `]*\s*:[*_` + "`" + `]*\s*(.*?)[\s*_` + "`" + `]*$`)

// parseReturn extracts the agent's return block (last occurrence of each key wins).
func parseReturn(out string) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if g := returnRe.FindStringSubmatch(l); g != nil {
			m[g[1]] = strings.TrimSpace(g[2])
		}
	}
	return m
}

func firstWord(s string) string {
	f := strings.Fields(strings.ToLower(s))
	if len(f) == 0 {
		return ""
	}
	return strings.Trim(f[0], ".,;:|")
}

func firstLine(s string) string { l, _, _ := strings.Cut(strings.TrimSpace(s), "\n"); return l }

// agent runs one headless agent process in dir and returns its parsed return block.
// alive is false when the run was killed (state must not be updated).
func (r *runner) agent(name string, it Item, label, briefArgs, dir string) (out map[string]string, alive bool) {
	title := strings.TrimSpace(fmt.Sprintf("factory %s %s", fid(it.ID), label))
	msg := fmt.Sprintf("Run `factory brief %s` and follow it exactly. Finish with the return block it specifies.", briefArgs)
	tmpl, err := r.agentCmdTemplate(name)
	if err != nil {
		r.log("%s %s: can't start agent: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	sid := newSessionID()
	cmdStr := strings.NewReplacer("{agent}", shellQuote(name), "{title}", shellQuote(title),
		"{message}", shellQuote(msg), "{dir}", shellQuote(dir), "{session}", shellQuote(sid)).Replace(tmpl)
	logPath := filepath.Join(r.root, ".factory", "logs", "jobs",
		fmt.Sprintf("%s-%s-%s.log", time.Now().Format("20060102-150405"), fid(it.ID), slugify(label)))
	f, err := os.Create(logPath)
	if err != nil {
		r.log("%s %s: can't create log: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	defer f.Close()
	fmt.Fprintf(f, "$ %s\n(cwd %s)\n\n", cmdStr, dir)
	var buf bytes.Buffer
	cmd := exec.Command("bash", "-c", cmdStr)
	cmd.Dir = dir
	cmd.Stdout = io.MultiWriter(f, &buf)
	cmd.Stderr = f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(),
		"PATH="+r.exeDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no",
		"FACTORY_JOB="+label, "FACTORY_ITEM="+strconv.Itoa(it.ID), "FACTORY_BACKEND="+r.backend)
	cmd.Env = append(cmd.Env, r.s.envFor(r.s.ctxFor(dir))...)
	r.log("%s %s → %s", tag(it), label, name)
	start := time.Now()
	hasSession := strings.Contains(tmpl, "{session}")
	if hasSession {
		r.s.addAgentSession(sid, it.ID, label)
	}
	r.mu.Lock()
	err = cmd.Start()
	if err == nil {
		r.procs[cmd] = true
	}
	r.mu.Unlock()
	if err != nil {
		if hasSession {
			r.s.removeAgentSession(sid)
		}
		r.log("%s %s: can't start agent: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	jid := r.s.addRunningJob(it.ID, label, name)
	defer r.s.removeRunningJob(jid)
	if hasSession {
		defer r.deleteSession(sid)
	}
	werr := cmd.Wait()
	r.mu.Lock()
	delete(r.procs, cmd)
	r.mu.Unlock()
	if r.killed.Load() {
		return nil, false
	}
	secs := time.Since(start).Seconds()
	text := buf.String()
	claude := r.backend == "claude" && os.Getenv("FACTORY_AGENT_CMD") == ""
	parsed, u, calls := parseAgentOutput(claude, text)
	if parsed != text {
		text = parsed
		fmt.Fprintf(f, "\n--- result ---\n%s\n", text)
	}
	fmt.Fprint(f, formatTools(calls))
	out = parseReturn(text)
	out["_tail"] = lastLines(text, 20)
	model := ""
	if claude {
		model = claudeModel(r.s, name)
	}
	r.s.recordAgentRun(it.ID, label, name, model, secs, u, toolCounts(calls))
	if werr != nil {
		fmt.Fprintf(f, "\n[exit: %v]\n", werr)
	}
	fmt.Fprintf(f, "\n[%.0fs]\n", secs)
	return out, true
}

// parseAgentOutput extracts the agent's final text, usage and tool calls.
// Only claude output is JSON; other backends' text is returned unchanged so
// stray JSON-looking lines can't swallow the return block.
func parseAgentOutput(claude bool, out string) (text string, u agentUsage, calls []toolCall) {
	if claude {
		if parsed, u, calls, ok := parseClaudeJSON(out); ok {
			return parsed, u, calls
		}
	}
	return out, u, nil
}

// lastLines returns the last n lines of s.
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// deleteSession removes the agent session sid (FACTORY_SESSION_DELETE_CMD, default opencode).
// Failures are logged, never returned; an already-missing session is not a failure.
func (r *runner) deleteSession(sid string) {
	tmpl := os.Getenv("FACTORY_SESSION_DELETE_CMD")
	if tmpl == "" {
		tmpl = "opencode session delete {session}"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-c", strings.ReplaceAll(tmpl, "{session}", shellQuote(sid)))
	cmd.Dir = r.root
	cmd.Env = append(os.Environ(), "PATH="+r.exeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil {
		r.s.removeAgentSession(sid)
		return
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 && strings.Contains(strings.ToLower(string(out)), "not found") {
		r.s.removeAgentSession(sid)
		return
	}
	r.log("session cleanup %s: %v", sid, err)
}

func (r *runner) killAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.procs {
		if c.Process != nil {
			syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
	}
}

// stopOnDie kills running agents when cmdRun's goroutine panics (die), then re-panics
// so cmdRun's other defers and Main's handleDie still run.
func (r *runner) stopOnDie() {
	if p := recover(); p != nil {
		r.killAll()
		panic(p)
	}
}

// ---------------------------------------------------------------- jobs

func (r *runner) planJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "plan", fmt.Sprintf("plan %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	it = r.reload(it)
	if d := firstWord(out["DECISION"]); d == "park" || d == "needs-human" {
		reason := "plan: " + orDash(out["REASON"])
		r.s.needsYou(it, reason)
		r.log("%s needs you: %s", tag(it), reason)
		return
	}
	var missing []string
	for _, t := range r.s.tasks(it) {
		if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == "" {
			missing = append(missing, fmt.Sprintf("T%d", t.N))
		}
	}
	if len(missing) > 0 {
		reason := "planner left tasks without packets: " + strings.Join(missing, ", ")
		r.s.needsYou(it, reason)
		r.log("%s needs you: %s", tag(it), reason)
		return
	}
	r.log("%s planned (%d tasks)", tag(it), len(r.s.tasks(it)))
}

// decidedLines returns every DECIDED: line of a spec body, trimmed and without its leading "- ".
func decidedLines(spec string) []string {
	var out []string
	for _, l := range strings.Split(spec, "\n") {
		l = strings.TrimSpace(l)
		if !strings.Contains(l, "DECIDED:") {
			continue
		}
		out = append(out, strings.TrimSpace(strings.TrimPrefix(l, "- ")))
	}
	return out
}

// groomJob asks the overseer to plan a backlog item. It becomes ready only if the overseer says so
// and readyProblems agrees. If the overseer says ready but readyProblems fails, the first such
// failure records a groom-rejected event and leaves the item groomable so the next run retries it
// with the problems in its brief; a second failure sets a planner note so later runs stop retrying.
func (r *runner) groomJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "plan backlog", fmt.Sprintf("groom %d", it.ID), r.factoryWT)
	if !alive {
		return
	}
	it = r.reload(it)
	pr := readyProblems(r.s, it)
	if firstWord(out["DECISION"]) == "ready" && len(pr) == 0 {
		r.s.setStatus(it, "ready", "planned by overseer")
		r.mu.Lock()
		r.planned = append(r.planned, fid(it.ID)+" "+it.Title)
		for _, l := range decidedLines(r.s.getDoc("spec", it.ID, 0)) {
			r.decided = append(r.decided, fid(it.ID)+": "+l)
		}
		r.mu.Unlock()
		r.log("%s planned and ready (%d tasks)", tag(it), len(r.s.tasks(it)))
		return
	}
	if firstWord(out["DECISION"]) == "ready" && len(pr) > 0 {
		if _, n := r.s.lastEvent(it.ID, "groom-rejected"); n == 0 {
			r.s.event(it.ID, "groom-rejected", strings.Join(pr, "; "), 0)
			r.log("%s plan incomplete, retrying next run: %s", tag(it), strings.Join(pr, "; "))
			return
		}
	}
	note := "planner: " + orDash(out["REASON"])
	if len(pr) > 0 {
		note += "; " + strings.Join(pr, "; ")
	}
	r.s.exec("UPDATE items SET park_reason=? WHERE id=?", note, it.ID)
	r.log("%s needs you: %s", tag(it), note)
}

// retroJob asks the overseer to refresh the code map and lessons. "unchanged" bumps the map's
// timestamp so the map stops counting as stale.
func (r *runner) retroJob() {
	out, alive := r.agent("factory-overseer", retroItem, "retro", "retro", r.factoryWT)
	if !alive {
		return
	}
	d := firstWord(out["DECISION"])
	if d == "unchanged" {
		r.s.exec("UPDATE docs SET updated=? WHERE item_id=0 AND task_n=0 AND kind='map'", now())
	}
	r.log("%s map %s: %s", tag(retroItem), orDash(d), orDash(out["REASON"]))
}

func (r *runner) buildJob(it Item, t Task, fix bool) {
	wt := featureWorktree(r.s, it)
	args := fmt.Sprintf("build %d T%d", it.ID, t.N)
	label := fmt.Sprintf("build T%d", t.N)
	if fix {
		r.s.exec("UPDATE tasks SET fixes=fixes+1 WHERE item_id=? AND n=?", it.ID, t.N)
		args += " --fix"
		label = fmt.Sprintf("fix T%d", t.N)
	}
	start := now()
	out, alive := r.agent("factory-builder", it, label, args, wt)
	if !alive {
		return
	}
	if r.changedDuring(it, t.N, start, label) {
		gitRun(wt, "reset", "-q", "--hard", "HEAD")
		gitRun(wt, "clean", "-fdq")
		return
	}
	t = r.s.task(it, strconv.Itoa(t.N))
	if firstWord(out["STATUS"]) != "" {
		r.agentAnswered(it, label)
	}
	switch firstWord(out["STATUS"]) {
	case "done":
	case "blocked", "failed":
		r.block(it, t, fmt.Sprintf("builder %s: %s", firstWord(out["STATUS"]), orDash(out["NOTE"])))
		return
	default:
		if st, _ := gitRun(wt, "status", "--short"); st != "" {
			stat, _ := gitRun(wt, "diff", "--stat")
			r.log("%s %s: no STATUS, work left in worktree → continue", tag(it), label)
			r.failRound(it, t, "previous attempt ran out of budget before finishing (no STATUS block); "+
				"continue from the uncommitted changes, don't restart.\n\ngit status --short:\n"+st+
				"\n\ngit diff --stat:\n"+orDash(stat)+"\n\nlast output:\n"+out["_tail"], true)
			return
		}
		if r.agentDied(it, label) {
			return
		}
		r.block(it, t, "builder returned no STATUS block (see .factory/logs/jobs)")
		return
	}
	ok, summary := runGate(r.s, wt, it.ID, t.N, nil)
	if !ok {
		r.log("%s %s: gate FAIL after build", tag(it), label)
		r.failRound(it, t, "gate failed after the builder finished:\n"+summary, true)
		return
	}
	subject := fmt.Sprintf("%s: T%d %s", kindScope(it), t.N, t.Title)
	if fix {
		subject += fmt.Sprintf(" (fix %d)", t.Fixes)
	}
	gitRun(wt, "add", "-A")
	if o, ok := gitRun(wt, "commit", "-q", "--allow-empty", "--no-verify", "-m", subject); !ok {
		r.block(it, t, "commit failed: "+firstLine(o))
		return
	}
	sha, _ := gitRun(wt, "rev-parse", "HEAD")
	stat, _ := gitRun(wt, "diff", "--shortstat", "HEAD~1", "HEAD")
	r.s.exec("UPDATE tasks SET status='built', sha=?, note=?, updated=? WHERE item_id=? AND n=?", sha, out["NOTE"], now(), it.ID, t.N)
	r.s.event(it.ID, "commit", strings.TrimSpace(sha[:8]+" "+stat), t.N)
	r.log("%s %s → done, gate PASS, committed %s %s", tag(it), label, sha[:8], stat)
}

// changedDuring reports whether task n's job result must be discarded: the task was reset to
// todo (packet rewritten) after the job started, or a re-run reset of the worktree is pending.
func (r *runner) changedDuring(it Item, n int, start float64, label string) bool {
	t := r.s.task(it, strconv.Itoa(n))
	if (t.Updated > start && t.Status == "todo") || r.s.rerunFrom(it.ID) != "" {
		r.log("%s %s: task changed during job; result discarded", tag(it), label)
		return true
	}
	return false
}

func (r *runner) verifyJob(it Item, t Task) {
	start := now()
	label := fmt.Sprintf("verify T%d", t.N)
	out, alive := r.agent("factory-verifier", it, label,
		fmt.Sprintf("verify %d T%d --tests", it.ID, t.N), featureWorktree(r.s, it))
	if !alive || r.changedDuring(it, t.N, start, label) {
		return
	}
	if out["VERDICT"] == "" {
		if r.agentDied(it, label) {
			return // task stays built; nextAction verifies it again
		}
	} else {
		r.agentAnswered(it, label)
	}
	t = r.s.task(it, strconv.Itoa(t.N))
	if strings.ToUpper(firstWord(out["VERDICT"])) == "PASS" {
		r.s.exec("UPDATE tasks SET status='verified', updated=? WHERE item_id=? AND n=?", now(), it.ID, t.N)
		r.s.event(it.ID, "task", "verified", t.N)
		r.s.refreshItemStatus(it.ID)
		r.log("%s verify T%d → PASS", tag(it), t.N)
		return
	}
	reason := out["TOP"]
	if out["VERDICT"] == "" {
		reason = "verifier returned no VERDICT block"
	}
	r.log("%s verify T%d → FAIL: %s", tag(it), t.N, orDash(reason))
	r.failRound(it, t, orDash(reason), r.s.getDoc("verify", it.ID, t.N) == "")
}

// failRound records a failed attempt: back to the builder in fix mode, or blocked after 2 fix rounds.
func (r *runner) failRound(it Item, t Task, findings string, writeDoc bool) {
	if writeDoc {
		r.s.putDoc("verify", "Verdict: FAIL\n\n## Findings\n- [blocking] "+findings, it.ID, t.N)
	}
	if t.Fixes >= 2 {
		r.block(it, t, fmt.Sprintf("still failing after %d fix rounds: %s", t.Fixes, firstLine(findings)))
		return
	}
	r.s.exec("UPDATE tasks SET status='failed', note=?, updated=? WHERE item_id=? AND n=?", firstLine(findings), now(), it.ID, t.N)
	r.s.event(it.ID, "task", "failed: "+firstLine(findings), t.N)
}

// block marks a task blocked; nextAction then schedules a rescope (or needs-you).
func (r *runner) block(it Item, t Task, reason string) {
	r.s.exec("UPDATE tasks SET status='blocked', note=?, updated=? WHERE item_id=? AND n=?", reason, now(), it.ID, t.N)
	r.s.event(it.ID, "task", "blocked: "+reason, t.N)
	r.log("%s T%d blocked: %s", tag(it), t.N, reason)
}

// maxRescopes is how many times an item may be sent to the overseer for a rescope
// before it goes back to backlog as "needs you".
const maxRescopes = 2

// rescopeJob asks the overseer to replan an item whose task ran out of retries.
// On a clean rescope the todo tasks get a fresh fix budget; anything else (no
// rescoped DECISION, or a task still blocked) sends the item back to backlog.
func (r *runner) rescopeJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "rescope", fmt.Sprintf("rescope %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	if out["DECISION"] == "" {
		if r.agentDied(it, "rescope") {
			return // retry next tick; the rescope isn't counted yet
		}
	} else {
		r.agentAnswered(it, "rescope")
	}
	r.s.exec("UPDATE items SET rescopes=rescopes+1 WHERE id=?", it.ID)
	it = r.reload(it)
	reason := orDash(out["REASON"])
	still := false
	for _, t := range r.s.tasks(it) {
		if t.Status == "blocked" {
			still = true
			break
		}
	}
	if firstWord(out["DECISION"]) != "rescoped" || still {
		r.s.needsYou(it, "rescope: "+reason)
		r.log("%s needs you: rescope: %s", tag(it), reason)
		return
	}
	r.s.exec("UPDATE tasks SET fixes=0 WHERE item_id=? AND status='todo'", it.ID)
	r.s.event(it.ID, "item", "rescoped: "+reason, 0)
	r.log("%s rescoped (%d/%d): %s", tag(it), it.Rescopes, maxRescopes, reason)
}

func (r *runner) judgeJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "judge", fmt.Sprintf("judge %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	it = r.reload(it)
	if !allVerified(r.s.tasks(it)) {
		r.s.refreshItemStatus(it.ID)
		r.log("%s judge → tasks added; back to building", tag(it))
		return
	}
	reason := orDash(out["REASON"])
	if out["DECISION"] == "" {
		if r.agentDied(it, "judge") {
			return // item stays judging; nextAction schedules the judge again
		}
	} else {
		r.agentAnswered(it, "judge")
	}
	switch firstWord(out["DECISION"]) {
	case "merge":
		r.s.setStatus(it, "merging", "")
		r.log("%s judge → merge", tag(it))
	case "park", "needs-human":
		r.s.needsYou(it, "judge: "+reason)
		r.log("%s needs you: %s", tag(it), "judge: "+reason)
	case "tasks-added":
		r.s.needsYou(it, "judge said tasks-added but added none")
		r.log("%s needs you: judge said tasks-added but added none", tag(it))
	default:
		r.s.needsYou(it, "judge returned no DECISION block")
		r.log("%s needs you: judge returned no DECISION block", tag(it))
	}
}

// syncFactory rebases the integration branch onto main if main moved. On an unresolved
// conflict it aborts, records a needs-you note, and merging into factory continues.
// it may be the zero Item (start of run).
func (r *runner) syncFactory(it Item) bool {
	mb := mainBranch(r.s)
	fw := r.factoryWT
	if isAncestor(fw, mb, integrationBranch) {
		r.s.setFactoryConflict("")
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
		r.s.setFactoryConflict("")
		r.syncTags(fw)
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
	r.s.setFactoryConflict("")
	r.syncTags(fw)
	return true
}

const factoryConflictKey = "factory_conflict"

func (s *Store) factoryConflict() string { return s.meta(factoryConflictKey) }

func (s *Store) setFactoryConflict(note string) {
	if note == "" {
		s.exec("DELETE FROM meta WHERE key=?", factoryConflictKey)
		return
	}
	s.setMeta(factoryConflictKey, note)
}

// giveUpRebase aborts an in-progress rebase, records a needs-you note in meta and
// stops further rebase attempts this run; merging into factory continues.
func (r *runner) giveUpRebase(fw string, files []string) {
	gitRun(fw, "rebase", "--abort")
	note := "factory conflicts with " + mainBranch(r.s) + ": " + orDash(strings.Join(files, ", "))
	r.s.setFactoryConflict(note)
	r.rebaseGaveUp.Store(true)
	r.log("needs you: %s; merging into factory continues, land waits", note)
}

// syncTags re-points semver tags after factory's history was rewritten.
func (r *runner) syncTags(dir string) {
	if r.s.cfg("tagging", "off") == "semver" {
		syncTags(r.s, dir, r.log)
	}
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
					r.s.needsYou(it, "merging factory failed: "+firstLine(out))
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
					r.s.needsYou(it, "merge conflict with factory unresolved: "+orDash(res["REASON"]))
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
			r.s.needsYou(it, "squash merge failed: "+firstLine(out))
			r.log("%s needs you: squash merge failed", tag(it))
			return
		}
		r.stageHistory(it, fw)
		subject, body := r.mergeMessage(it)
		if _, clean := gitRun(fw, "diff", "--cached", "--quiet"); !clean {
			if out, ok := gitRun(fw, "commit", "-q", "--no-verify", "-m", subject, "-m", body); !ok {
				gitRun(fw, "reset", "-q", "--hard")
				r.s.needsYou(it, "squash commit failed: "+firstLine(out))
				return
			}
		}
		sha, _ := gitRun(fw, "rev-parse", "HEAD")
		r.s.exec("UPDATE items SET merged_sha=? WHERE id=?", sha, it.ID)
		r.log("%s squashed into factory: %s %s", tag(it), sha[:8], subject)
		if r.s.cfg("tagging", "off") == "semver" {
			if v, err := tagCommit(r.s, fw, it, sha, subject); err != nil {
				r.log("%s warning: tagging failed: %v", tag(it), err)
			} else if v != "" {
				r.log("%s tagged %s", tag(it), v)
			}
		}
	}
	removeWorktree(r.root, wt)
	gitRun(r.root, "branch", "-D", branchName(it))
	r.s.exec("UPDATE items SET slot=0 WHERE id=?", it.ID)
	r.s.setStatus(r.reload(it), "merged", "")
	r.mu.Lock()
	_, cost, mins := itemUsage(r.s, it.ID, now())
	r.merged = append(r.merged, fmt.Sprintf("%s %s: %s | %.0fm $%.2f", fid(it.ID), kindScope(it), it.Title, mins, cost))
	r.mu.Unlock()
}

// stageHistory writes the item's history (as merged) and the project history
// into the integration worktree fw and stages them for the squash commit.
// Failures only warn: the merge still commits the code.
func (r *runner) stageHistory(it Item, fw string) {
	h := r.reload(it)
	h.Status = "merged"
	err := historyWriteItem(r.s, h, fw)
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
		for _, t := range r.s.tasks(it) {
			lines = append(lines, fmt.Sprintf("- T%d %s", t.N, t.Title))
		}
		body = strings.Join(lines, "\n")
	}
	return subject, body + fmt.Sprintf("\n\nFactory-Item: %s", fid(it.ID))
}

// ---------------------------------------------------------------- recovery & summary

// recover repairs state left by an interrupted run: aborted rebases/merges, stray squashes, missing worktrees.
func (r *runner) recover() {
	r.s.clearRunningJobs()
	if ids := r.s.agentSessions(); len(ids) > 0 {
		for _, id := range ids {
			r.deleteSession(id)
		}
		r.log("recover: deleted %d leftover agent session(s)", len(ids))
	}
	for _, it := range r.s.itemsWithStatus(inFlight) {
		if it.Slot == 0 { // from an older factory version: move into a slot
			legacy := featureWorktree(r.s, it)
			slot := r.freeSlot()
			r.s.exec("UPDATE items SET slot=? WHERE id=?", slot, it.ID)
			it = r.reload(it)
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
				r.s.exec("UPDATE tasks SET status='todo', sha='', fixes=0 WHERE item_id=?", it.ID)
				r.s.exec("UPDATE items SET slot=0 WHERE id=?", it.ID)
				r.s.setStatus(it, "ready", "worktree and branch missing; restarting")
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
	for _, it := range r.s.itemsWithStatus([]string{"backlog"}) {
		if strings.HasPrefix(it.ParkReason, "planner:") {
			needs = append(needs, it)
		}
	}
	if len(needs) > 0 {
		r.log("needs you (%d), edit the spec then `factory set <id> --replan`:", len(needs))
		for _, it := range needs {
			r.log("  %s %s: %s", fid(it.ID), it.Title, strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "planner:")))
		}
	}
	var you []Item
	for _, it := range r.s.itemsWithStatus([]string{"backlog"}) {
		if isNeedsYou(it) {
			you = append(you, it)
		}
	}
	if len(you) > 0 {
		r.log("%s", st(tui.Red, fmt.Sprintf("needs you (%d):", len(you))))
		for _, it := range you {
			r.log("  %s", st(tui.Red, fmt.Sprintf("%s %s: %s, %s", fid(it.ID), kindScope(it), it.Title, orDash(it.ParkReason))))
		}
	}
	var waiting []Item
	for _, it := range r.s.itemsWithStatus([]string{"ready"}) {
		if waitingNote(r.s, it) != "" {
			waiting = append(waiting, it)
		}
	}
	if len(waiting) > 0 {
		r.log("waiting (%d):", len(waiting))
		for _, it := range waiting {
			r.log("  %s %s: %s", fid(it.ID), it.Title, waitingNote(r.s, it))
		}
	}
	counts := map[string]int{}
	for _, it := range r.s.itemsWithStatus([]string{"backlog", "ready", "building", "judging", "merging"}) {
		counts[it.Status]++
	}
	r.log("remaining: ready=%d building=%d judging=%d merging=%d backlog=%d",
		counts["ready"], counts["building"], counts["judging"], counts["merging"], counts["backlog"])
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
