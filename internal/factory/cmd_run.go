package factory

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"factory/internal/tui"
)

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
			if !r.stopping.Load() && !r.backingOff() {
				r.activate()
				r.launch()
			}
		}
		r.refresh()
		if len(r.running) == 0 {
			if r.backingOff() && !r.stopping.Load() {
				// Store errors paused the scheduler: wait out the backoff instead of exiting.
				r.mu.Lock()
				until := r.backoffUntil
				r.mu.Unlock()
				select {
				case <-time.After(time.Until(until)):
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
				continue
			}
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

// stopOnDie kills running agents when cmdRun's goroutine panics (die), then re-panics
// so cmdRun's other defers and Main's handleDie still run.
func (r *runner) stopOnDie() {
	if p := recover(); p != nil {
		r.killAll()
		panic(p)
	}
}
