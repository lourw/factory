package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"factory/internal/tui"
)

// maxAgentRetries is how many times in a row the same job may die without its
// return block before the runner gives up on it.
const maxAgentRetries = 3

const (
	storeBackoff   = 5 * time.Second // scheduler pause after a store error
	maxStoreErrors = 5               // consecutive store errors that end the run
)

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

	running      map[int]string    // item id → job label (main goroutine only)
	started      map[int]time.Time // item id → job start (main goroutine only)
	runTag       map[int]string    // item id → tag(it) (main goroutine only)
	done         chan int
	stopping     atomic.Bool
	killed       atomic.Bool
	backoffUntil time.Time // scheduler pauses until then after a store error; guarded by mu
	storeErrs    int       // consecutive store errors this run; guarded by mu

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

// storeErr logs a store error and backs the scheduler off; after maxStoreErrors in a row it
// stops the run. It returns err != nil, so callers write: if r.storeErr(it, "what", err) { return }.
func (r *runner) storeErr(it Item, what string, err error) bool {
	if err == nil {
		return false
	}
	r.mu.Lock()
	r.storeErrs++
	n := r.storeErrs
	r.backoffUntil = time.Now().Add(storeBackoff)
	r.mu.Unlock()
	if it.ID != 0 {
		r.log("%s store error (%s): %v; backing off 5s", tag(it), what, err)
	} else {
		r.log("store error (%s): %v; backing off 5s", what, err)
	}
	if n >= maxStoreErrors && !r.stopping.Load() {
		r.stopping.Store(true)
		r.log("stopping: %d store errors in a row", maxStoreErrors)
	}
	return true
}

// backingOff reports whether the scheduler is paused after a recent store error.
func (r *runner) backingOff() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return time.Now().Before(r.backoffUntil)
}

// storeOK resets the consecutive store-error count after a clean scheduling pass.
func (r *runner) storeOK() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.storeErrs = 0
}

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

func (r *runner) reload(it Item) (Item, error) { return r.s.itemErr(strconv.Itoa(it.ID)) }

func (r *runner) dryRun() {
	fmt.Printf("dry run: slots=%d\n", r.slots)
	inflight, err := r.s.itemsWithStatusErr(inFlight)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
	for _, it := range inflight {
		d, err := r.nextAction(it)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}
		label := d.label
		if label == "" {
			label = "-"
		}
		fmt.Printf("  %s %-9s next: %s\n", tag(it), it.Status, label)
	}
	free := r.slots - len(inflight)
	r.readyPlanned(true)
	ready, err := r.s.itemsWithStatusErr([]string{"ready"})
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
	for _, it := range ready {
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
	its, err := r.s.itemsWithStatusErr([]string{"backlog"})
	if r.storeErr(Item{}, "list backlog", err) {
		return Item{}, false
	}
	for _, it := range its {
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
	ms, err := r.s.mergedSinceErr(ts)
	if r.storeErr(Item{}, "merged since", err) {
		return false
	}
	return len(ms) >= n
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
			_, err = r.s.execErr("UPDATE items SET requires=?, updated=? WHERE id=?", req, now(), it.ID)
			if err == nil {
				err = r.s.putDocErr("spec", rest, it.ID, 0)
			}
			if err == nil {
				err = r.s.eventErr(it.ID, "doc", "requires from spec: "+req, 0)
			}
			var re Item
			if err == nil {
				re, err = r.reload(it)
			}
			if r.storeErr(it, "ready", err) {
				return false
			}
			it = re
		}
	}
	if len(readyProblems(r.s, it)) > 0 || r.s.staleCount(it) > 0 {
		return false
	}
	ts, err := r.s.tasksErr(it)
	if r.storeErr(it, "ready", err) {
		return false
	}
	if len(missingPackets(r.s, it, ts)) > 0 {
		return false
	}
	if dry {
		return true
	}
	if r.storeErr(it, "ready", r.s.setStatusErr(it, "ready", "readied without planning")) {
		return false
	}
	r.mu.Lock()
	r.planned = append(r.planned, fid(it.ID)+" "+it.Title)
	r.mu.Unlock()
	r.log("%s ready without planning (%d tasks)", tag(it), len(ts))
	return true
}

// readyPlanned readies every backlog item whose plan is complete (readyWithoutPlanning), or
// when dry prints them. Either way it marks them groomed so groomCandidate skips them.
func (r *runner) readyPlanned(dry bool) {
	if r.s.cfg("plan_backlog", "on") == "off" {
		return
	}
	its, err := r.s.itemsWithStatusErr([]string{"backlog"})
	if r.storeErr(Item{}, "list backlog", err) {
		return
	}
	for _, it := range its {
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
