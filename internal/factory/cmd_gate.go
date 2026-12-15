package factory

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"factory/internal/tui"
)

var (
	tailLines = envInt("FACTORY_TAIL", 30)
	hitRe     = regexp.MustCompile(`(?i)(error|fail|panic|exception|assert|expected|✗|×)`)
	negRe     = regexp.MustCompile(`(?i)\b0 (failed|errors?|failures)\b`)
	gateOrder = []string{"setup", "format", "lint", "typecheck", "test", "test_focused", "build"}
)

func envInt(name string, def int) int {
	var n int
	if _, err := fmt.Sscan(os.Getenv(name), &n); err == nil && n > 0 {
		return n
	}
	return def
}

// execCtx identifies where a command runs: its slot ("1", "int", "main", ...) and worktree.
type execCtx struct{ Slot, Worktree string }

func (s *Store) ctxFor(dir string) execCtx { return execCtx{slotOf(s, dir), dir} }

func (s *Store) cacheDir() string {
	p := s.cfg("cache_dir", filepath.Join(".factory", "cache"))
	if !filepath.IsAbs(p) {
		p = filepath.Join(s.root, p)
	}
	return filepath.Clean(p)
}

// expand fills {slot}, {cache} and {worktree} in a command or env template.
func (s *Store) expand(tmpl string, c execCtx) string {
	return strings.NewReplacer("{slot}", c.Slot, "{cache}", s.cacheDir(), "{worktree}", c.Worktree).Replace(tmpl)
}

// envForErr is the environment added to setup, gate, test and agent processes.
func (s *Store) envForErr(c execCtx) ([]string, error) {
	os.MkdirAll(s.cacheDir(), 0o755)
	env := []string{"FACTORY_SLOT=" + c.Slot, "FACTORY_CACHE=" + s.cacheDir(), "FACTORY_WORKTREE=" + c.Worktree}
	kv, err := s.GateEnv() // read everything first: one DB connection, and expand() queries too
	if err != nil {
		return nil, err
	}
	for _, e := range kv {
		env = append(env, strings.TrimPrefix(e[0], "env:")+"="+s.expand(e[1], c))
	}
	return env, nil
}

// defaultCheckTimeout is how long one setup, gate, test or format command may run.
const defaultCheckTimeout = 15 * time.Minute

// checkTimeout returns the check_timeout setting; 0 means no limit.
func (s *Store) checkTimeout() (time.Duration, error) {
	v := s.cfg("check_timeout", "")
	switch v {
	case "":
		return defaultCheckTimeout, nil
	case "off":
		return 0, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("bad check_timeout %q: want a duration like 15m, or off", v)
	}
	return d, nil
}

// runCheck runs cmd in root with its output in logdir/<name>.log. A command still
// running after timeout (0: no limit) is killed with everything it started, and fails.
func runCheck(root, name, cmd, logdir string, env []string, timeout time.Duration) (bool, float64, string) {
	log := filepath.Join(logdir, name+".log")
	f, err := os.Create(log)
	check(err)
	defer f.Close()
	start := time.Now()
	c := exec.Command("bash", "-c", cmd)
	c.Dir, c.Stdout, c.Stderr = root, f, f
	c.Env = append(os.Environ(), env...)
	if err := c.Start(); err != nil {
		fmt.Fprintf(f, "error: can't start: %v\n", err)
		return false, time.Since(start).Seconds(), log
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	var expired <-chan time.Time
	if timeout > 0 {
		t := time.NewTimer(timeout)
		defer t.Stop()
		expired = t.C
	}
	select {
	case err = <-done:
	case <-expired:
		kerr := killTree(c.Process.Pid)
		<-done
		b, _ := os.ReadFile(log)
		msg := fmt.Sprintf("\nerror: timed out after %s and was killed (a hung test?)", timeout)
		if last := strings.TrimSpace(lastLines(string(b), 1)); last != "" {
			msg += "; last output: " + last
		}
		fmt.Fprintln(f, msg)
		if kerr != nil {
			fmt.Fprintf(f, "error: child processes may still be running: %v\n", kerr)
		}
		return false, time.Since(start).Seconds(), log
	}
	return err == nil, time.Since(start).Seconds(), log
}

// killTree kills pid and all its descendants. The check stays in factory's own
// process group, so Ctrl-C and `factory stop --kill` still reach it; that rules
// out killing it by group. pid is killed even when its descendants can't be listed.
func killTree(pid int) error {
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=").Output()
	kids := map[int][]int{}
	for _, l := range strings.Split(string(out), "\n") {
		var p, pp int
		if n, _ := fmt.Sscan(l, &p, &pp); n == 2 {
			kids[pp] = append(kids[pp], p)
		}
	}
	tree := []int{pid}
	for i := 0; i < len(tree); i++ {
		tree = append(tree, kids[tree[i]]...)
	}
	for _, p := range tree {
		syscall.Kill(p, syscall.SIGKILL)
	}
	return err
}

func excerpt(log string) string {
	b, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	// Each hit plus up to 3 following lines; overlapping chunks merge, gaps get "…".
	var chosen []string
	last := -1 // index of the last line rendered
	for i, l := range lines {
		if !hitRe.MatchString(l) || negRe.MatchString(l) || last >= i+3 {
			continue
		}
		start := max(i, last+1)
		if last >= 0 && start > last+1 {
			chosen = append(chosen, "…")
		}
		for j := start; j <= i+3 && j < len(lines); j++ {
			chosen = append(chosen, fmt.Sprintf("%d: %s", j+1, lines[j]))
			last = j
		}
	}
	if len(chosen) == 0 {
		chosen = lines
	}
	if len(chosen) > tailLines {
		chosen = chosen[len(chosen)-tailLines:]
	}
	out := make([]string, len(chosen))
	for i, l := range chosen {
		if r := []rune(l); len(r) > 240 {
			l = string(r[:240])
		}
		out[i] = "  | " + l
	}
	return strings.Join(out, "\n")
}

func newLogdir(root string) string {
	d := filepath.Join(root, ".factory", "logs", fmt.Sprintf("%s-%d", time.Now().Format("20060102-150405"), os.Getpid()))
	check(os.MkdirAll(d, 0o755))
	return d
}

func rel(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}

// gateExcluded reports checks that are not part of the gate (run separately).
func gateExcluded(name string) bool {
	return name == "setup" || strings.HasSuffix(name, "_focused") || strings.HasSuffix(name, "_fix") || strings.HasPrefix(name, "env:")
}

// runGate runs gate checks in dir, records them, and returns success plus a compact summary.
// A store error aborts the run and is returned to the caller.
func runGate(s *Store, dir string, itemID, n int, names []string) (bool, string, error) {
	ctx := s.ctxFor(dir)
	env, err := s.envForErr(ctx) // loop-invariant; reading it first also surfaces store errors before gateRows
	if err != nil {
		return false, "", err
	}
	timeout, err := s.checkTimeout()
	if err != nil {
		return false, "", err
	}
	var rows []gateRow
	for _, g := range s.gateRows() {
		if !gateExcluded(g.Name) && (len(names) == 0 || contains(names, g.Name)) {
			rows = append(rows, g)
		}
	}
	if len(rows) == 0 {
		return true, "GATE: PASS (no checks configured)", nil
	}
	logdir := newLogdir(s.root)
	tree := ""
	if s.cfg("gate_cache", "on") != "off" {
		tree = treeKey(dir)
	}
	var out, failed []string
	for _, g := range rows {
		key := ""
		if tree != "" {
			h := sha1.Sum([]byte(g.Cmd))
			key = tree + ":" + hex.EncodeToString(h[:])
			pass, err := s.GateCachePass(g.Name, key)
			if err != nil {
				return false, "", err
			}
			if pass {
				out = append(out, fmt.Sprintf("PASS %s (cached)", g.Name))
				continue
			}
		}
		ok, secs, log := runCheck(dir, g.Name, s.expand(g.Cmd, ctx), logdir, env, timeout)
		if err := s.RecordGateRun(itemID, n, g.Name, ok, secs, log, key); err != nil {
			return false, "", err
		}
		switch {
		case ok:
			out = append(out, fmt.Sprintf("PASS %s (%.0fs)", g.Name, secs))
		case g.KnownFailing:
			out = append(out, fmt.Sprintf("KNOWN-FAIL %s (%.0fs, pre-existing; ignored) log: %s", g.Name, secs, rel(s.root, log)))
		default:
			out = append(out, fmt.Sprintf("FAIL %s (%.0fs) log: %s\n%s", g.Name, secs, rel(s.root, log), excerpt(log)))
			failed = append(failed, g.Name)
		}
	}
	if len(failed) > 0 {
		return false, strings.Join(out, "\n") + fmt.Sprintf("\nGATE: FAIL (%s)", strings.Join(failed, ", ")), nil
	}
	return true, strings.Join(out, "\n") + "\nGATE: PASS", nil
}

// runSetup runs the `setup` gate entry (if any) in dir.
func runSetup(s *Store, dir string, itemID int) (bool, string, error) {
	cmd, err := s.GateCmd("setup")
	if err == sql.ErrNoRows {
		return true, "", nil
	}
	if err != nil {
		return false, "", err
	}
	ctx := s.ctxFor(dir)
	env, err := s.envForErr(ctx)
	if err != nil {
		return false, "", err
	}
	timeout, err := s.checkTimeout()
	if err != nil {
		return false, "", err
	}
	ok, secs, log := runCheck(dir, "setup", s.expand(cmd, ctx), newLogdir(s.root), env, timeout)
	if err := s.RecordGateRun(itemID, 0, "setup", ok, secs, log, ""); err != nil {
		return false, "", err
	}
	if ok {
		return true, fmt.Sprintf("PASS setup (%.0fs)", secs), nil
	}
	return false, fmt.Sprintf("FAIL setup (%.0fs) log: %s\n%s", secs, rel(s.root, log), excerpt(log)), nil
}

func gateList(s *Store) {
	rows := s.gateRows()
	if len(rows) == 0 {
		fmt.Println("(no gate checks; factory gate config <name> '<cmd>')")
		return
	}
	for _, g := range rows {
		suffix := ""
		if g.KnownFailing {
			suffix = "  [known-failing]"
		}
		if strings.HasPrefix(g.Name, "env:") {
			fmt.Printf("env %-9s %s\n", strings.TrimPrefix(g.Name, "env:"), g.Cmd)
			continue
		}
		fmt.Printf("%-13s %s%s\n", g.Name, g.Cmd, suffix)
	}
}

func cmdGate(a Args) {
	if a.pos(0) == "config" {
		a.Pos = a.Pos[1:]
		gateConfig(a)
		return
	}
	s := cur()
	itemID, n := 0, 0
	if ref, ok := a.flag("item"); ok {
		itemID = s.item(ref).ID
	}
	if t, ok := a.flag("task"); ok {
		n = taskN(t)
	}
	if len(s.gateRows()) == 0 {
		die("no gate checks configured (factory gate config <name> '<cmd>')")
	}
	ok, summary, err := runGate(s, worktreeTop(), itemID, n, a.Pos)
	if err != nil {
		die("%v", err)
	}
	fmt.Println(summary)
	if !ok {
		os.Exit(1)
	}
}

func shellQuote(s string) string {
	if s != "" && regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`).MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func cmdTest(a Args) {
	s := cur()
	if len(a.Pos) == 0 {
		die("usage: factory test <path or pattern>")
	}
	cmd, err := s.GateCmd("test_focused")
	if err != nil {
		die("no test_focused configured (factory gate config test_focused '<cmd> {}')")
	}
	run, hasRun := a.flag("run")
	if hasRun && !strings.Contains(cmd, "{run}") {
		die("test_focused has no {run} placeholder (factory gate config test_focused '... {run}')")
	}
	rq := "''"
	if hasRun {
		rq = shellQuote(run)
	}
	cmd = strings.ReplaceAll(cmd, "{run}", rq)
	q := make([]string, len(a.Pos))
	for i, p := range a.Pos {
		q[i] = shellQuote(p)
	}
	args := strings.Join(q, " ")
	if strings.Contains(cmd, "{}") {
		cmd = strings.ReplaceAll(cmd, "{}", args)
	} else {
		cmd += " " + args
	}
	ctx := s.ctxFor(worktreeTop())
	timeout, err := s.checkTimeout()
	if err != nil {
		die("%v", err)
	}
	ok, secs, log := runCheck(worktreeTop(), "test_focused", s.expand(cmd, ctx), newLogdir(s.root), s.envFor(ctx), timeout)
	if err := s.RecordGateRun(0, 0, "test_focused", ok, secs, log, ""); err != nil {
		die("%v", err)
	}
	if ok {
		fmt.Printf("PASS test_focused (%.0fs)\n", secs)
		return
	}
	fmt.Printf("FAIL test_focused (%.0fs) log: %s\n%s\n", secs, rel(s.root, log), excerpt(log))
	os.Exit(1)
}

func cmdFmt(a Args) {
	s := cur()
	cmd, err := s.GateCmd("format_fix")
	if err != nil {
		die("no format_fix configured (factory gate config format_fix '<cmd>')")
	}
	ctx := s.ctxFor(worktreeTop())
	timeout, err := s.checkTimeout()
	if err != nil {
		die("%v", err)
	}
	ok, secs, log := runCheck(worktreeTop(), "format_fix", s.expand(cmd, ctx), newLogdir(s.root), s.envFor(ctx), timeout)
	if err := s.RecordGateRun(0, 0, "format_fix", ok, secs, log, ""); err != nil {
		die("%v", err)
	}
	if ok {
		fmt.Printf("PASS format_fix (%.0fs)\n", secs)
		return
	}
	fmt.Printf("FAIL format_fix (%.0fs) log: %s\n%s\n", secs, rel(s.root, log), excerpt(log))
	os.Exit(1)
}

func gateConfig(a Args) {
	s := cur()
	if _, ok := a.flag("env"); len(a.Pos) == 0 && !ok {
		gateList(s)
		return
	}
	name, cmd := a.Pos[0], a.rest(1)
	if env, ok := a.flag("env"); ok {
		name, cmd = "env:"+env, a.rest(0)
	}
	if cmd == "" {
		c, err := s.GateCmd(name)
		if err != nil {
			die("no gate check %s", name)
		}
		fmt.Println(c)
		return
	}
	if cmd == "n/a" || cmd == "-" {
		s.exec("DELETE FROM gate WHERE name=?", name)
		fmt.Printf("removed %s\n", name)
		return
	}
	ord := 50
	for i, n := range gateOrder {
		if n == name {
			ord = i
		}
	}
	kf := 0
	if a.Bools["known-failing"] {
		kf = 1
	}
	s.exec(`INSERT INTO gate(name,cmd,ord,known_failing) VALUES(?,?,?,?)
	        ON CONFLICT(name) DO UPDATE SET cmd=excluded.cmd, known_failing=excluded.known_failing`, name, cmd, ord, kf)
	suffix := ""
	if kf == 1 {
		suffix = "  [known-failing]"
	}
	fmt.Printf("%s: %s%s\n", name, cmd, suffix)
}

// ---------------------------------------------------------------- reporting

// passColor colors a gate pass rate by health.
func passColor(p float64) tui.Style {
	switch {
	case p >= 0.95:
		return tui.Green
	case p >= 0.8:
		return tui.Yellow
	}
	return tui.Red
}

func cmdStats(a Args) {
	for _, p := range projectsFor(a.Bools["all"]) {
		s := p.s
		fmt.Println(st(tui.Bold, "== "+filepath.Base(p.root)))
		items := s.items("")
		by := map[string]int{}
		for _, it := range items {
			by[it.Status]++
		}
		var parts []string
		for _, st := range statuses {
			if by[st] > 0 {
				parts = append(parts, fmt.Sprintf("%s=%d", st, by[st]))
			}
		}
		if len(parts) == 0 {
			parts = []string{"none"}
		}
		fmt.Println("items: " + strings.Join(parts, ", "))
		var leads []float64
		for _, it := range items {
			if it.Status != "merged" {
				continue
			}
			if d, err := s.Store.MergedAt(it.ID); err == nil && d > 0 {
				leads = append(leads, (d-it.Created)/3600)
			}
		}
		if len(leads) > 0 {
			sort.Float64s(leads)
			fmt.Printf("lead time (created→merged): median %.1fh, n=%d\n", leads[len(leads)/2], len(leads))
		}
		c, f, b, err := s.Store.TaskTotals()
		check(err)
		if c > 0 {
			fmt.Printf("tasks: %d, fix rounds: %d (%.2f/task), blocked now: %d\n", c, f, float64(f)/float64(c), b)
		}
		stats, err := s.Store.RecentGateStats(200)
		check(err)
		for _, g := range stats {
			fmt.Printf("gate %-13s runs=%-4d %s  avg=%.0fs\n", g.Name, g.Runs, st(passColor(g.Pass), fmt.Sprintf("pass=%.0f%%", g.Pass*100)), g.Secs)
		}
		printAgentStats(s)
	}
}

// topTools formats the n most-called tools as "Bash 9.0/run, Read 5.0/run".
func topTools(counts map[string]int, runs, n int) string {
	if runs == 0 {
		return ""
	}
	names := make([]string, 0, len(counts))
	for k := range counts {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	if len(names) > n {
		names = names[:n]
	}
	parts := make([]string, len(names))
	for i, k := range names {
		parts[i] = fmt.Sprintf("%s %.1f/run", k, float64(counts[k])/float64(runs))
	}
	return strings.Join(parts, ", ")
}

// printAgentStats prints per-agent cost/token/duration lines and the cost per
// merged item; nothing when no agent runs are recorded.
func printAgentStats(s *Store) {
	ag, err := s.Store.AgentRunStats()
	check(err)
	type agentLine struct{ agent, line string }
	var lines []agentLine
	tools := map[string]map[string]int{}
	runs := map[string]int{}
	for _, a := range ag {
		lines = append(lines, agentLine{a.Agent, fmt.Sprintf("agent %-16s runs=%d cost=$%.2f avg=%.0fs in=%.0fk out=%.1fk", a.Agent, a.Runs, a.Cost, a.Secs, a.In/1000, a.Out/1000)})
		runs[a.Agent] = a.Runs
	}
	trs, err := s.Store.AgentRunTools()
	check(err)
	for _, tr := range trs {
		for _, p := range strings.Fields(tr[1]) {
			name, n, _ := strings.Cut(p, ":")
			c, _ := strconv.Atoi(n)
			if tools[tr[0]] == nil {
				tools[tr[0]] = map[string]int{}
			}
			tools[tr[0]][name] += c
		}
	}
	for _, l := range lines {
		fmt.Println(l.line)
		if t := topTools(tools[l.agent], runs[l.agent], 3); t != "" {
			fmt.Println("  tools: " + t)
		}
	}
	costs, err := s.Store.MergedItemCosts()
	check(err)
	var total float64
	for _, c := range costs {
		total += c
	}
	if len(costs) > 0 {
		sort.Float64s(costs)
		fmt.Printf("cost per merged item: median $%.2f, total $%.2f\n", costs[len(costs)/2], total)
	}
}

var (
	problemRe = regexp.MustCompile(`(?s)## Problem\n(.*?)(?:\n## |\z)`)
)

func exportItem(s *Store, it Item) {
	spec := s.getDoc("spec", it.ID, 0)
	problem := ""
	if m := problemRe.FindStringSubmatch(spec); m != nil {
		problem = strings.TrimSpace(m[1])
	}
	out := []string{"## " + kindScope(it) + ": " + it.Title, "", problem, "", "### Acceptance criteria"}
	for _, ac := range parseACs(spec) {
		out = append(out, fmt.Sprintf("- **%s**: %s", ac.ID, ac.Text))
	}
	out = append(out, "", "### Tasks")
	for _, t := range s.tasks(it) {
		line := fmt.Sprintf("- %s T%d %s", mark[t.Status], t.N, t.Title)
		if t.Sha != "" {
			line += " (" + t.Sha[:8] + ")"
		}
		out = append(out, line)
	}
	if msg := s.getDoc("merge-msg", it.ID, 0); msg != "" {
		out = append(out, "", "### Summary", msg)
	}
	out = append(out, "", "Status: "+it.Status)
	fmt.Println(strings.TrimSpace(strings.Join(out, "\n")))
}
