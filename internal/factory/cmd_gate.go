package factory

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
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
	var kv [][2]string // read everything first: one DB connection, and expand() queries too
	rows, err := s.db.Query("SELECT name, cmd FROM gate WHERE name LIKE 'env:%' ORDER BY name")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var name, val string
		if err := rows.Scan(&name, &val); err != nil {
			rows.Close()
			return nil, err
		}
		kv = append(kv, [2]string{strings.TrimPrefix(name, "env:"), val})
	}
	rows.Close()
	for _, e := range kv {
		env = append(env, e[0]+"="+s.expand(e[1], c))
	}
	return env, nil
}

func runCheck(root, name, cmd, logdir string, env []string) (bool, float64, string) {
	log := filepath.Join(logdir, name+".log")
	f, err := os.Create(log)
	check(err)
	defer f.Close()
	start := time.Now()
	c := exec.Command("bash", "-c", cmd)
	c.Dir, c.Stdout, c.Stderr = root, f, f
	c.Env = append(os.Environ(), env...)
	err = c.Run()
	return err == nil, time.Since(start).Seconds(), log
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

func (s *Store) recordRun(itemID, n int, name string, ok bool, secs float64, log, tree string) {
	okInt := 0
	if ok {
		okInt = 1
	}
	s.exec("INSERT INTO gate_runs(ts,item_id,task_n,name,ok,secs,log,tree) VALUES(?,?,?,?,?,?,?,?)", now(), itemID, n, name, okInt, secs, log, tree)
}

// cachedPass reports whether the latest run of name with this (non-empty) key passed.
func (s *Store) cachedPass(name, key string) bool {
	var ok int
	err := s.db.QueryRow("SELECT ok FROM gate_runs WHERE name=? AND tree=? AND tree<>'' ORDER BY id DESC LIMIT 1", name, key).Scan(&ok)
	return err == nil && ok == 1
}

func rel(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}

// gateExcluded reports checks that are not part of the gate (run separately).
func gateExcluded(name string) bool {
	return name == "setup" || strings.HasSuffix(name, "_focused") || strings.HasPrefix(name, "env:")
}

// runGate runs gate checks in dir, records them, and returns success plus a compact summary.
func runGate(s *Store, dir string, itemID, n int, names []string) (bool, string) {
	var rows []gateRow
	for _, g := range s.gateRows() {
		if !gateExcluded(g.Name) && (len(names) == 0 || contains(names, g.Name)) {
			rows = append(rows, g)
		}
	}
	if len(rows) == 0 {
		return true, "GATE: PASS (no checks configured)"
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
			if s.cachedPass(g.Name, key) {
				out = append(out, fmt.Sprintf("PASS %s (cached)", g.Name))
				continue
			}
		}
		ctx := s.ctxFor(dir)
		ok, secs, log := runCheck(dir, g.Name, s.expand(g.Cmd, ctx), logdir, s.envFor(ctx))
		s.recordRun(itemID, n, g.Name, ok, secs, log, key)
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
		return false, strings.Join(out, "\n") + fmt.Sprintf("\nGATE: FAIL (%s)", strings.Join(failed, ", "))
	}
	return true, strings.Join(out, "\n") + "\nGATE: PASS"
}

// runSetup runs the `setup` gate entry (if any) in dir.
func runSetup(s *Store, dir string, itemID int) (bool, string) {
	var cmd string
	if s.db.QueryRow("SELECT cmd FROM gate WHERE name='setup'").Scan(&cmd) != nil {
		return true, ""
	}
	ctx := s.ctxFor(dir)
	ok, secs, log := runCheck(dir, "setup", s.expand(cmd, ctx), newLogdir(s.root), s.envFor(ctx))
	s.recordRun(itemID, 0, "setup", ok, secs, log, "")
	if ok {
		return true, fmt.Sprintf("PASS setup (%.0fs)", secs)
	}
	return false, fmt.Sprintf("FAIL setup (%.0fs) log: %s\n%s", secs, rel(s.root, log), excerpt(log))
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
	ok, summary := runGate(s, worktreeTop(), itemID, n, a.Pos)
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
	var cmd string
	if err := s.db.QueryRow("SELECT cmd FROM gate WHERE name='test_focused'").Scan(&cmd); err != nil {
		die("no test_focused configured (factory gate config test_focused '<cmd> {}')")
	}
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
	ok, secs, log := runCheck(worktreeTop(), "test_focused", s.expand(cmd, ctx), newLogdir(s.root), s.envFor(ctx))
	s.recordRun(0, 0, "test_focused", ok, secs, log, "")
	if ok {
		fmt.Printf("PASS test_focused (%.0fs)\n", secs)
		return
	}
	fmt.Printf("FAIL test_focused (%.0fs) log: %s\n%s\n", secs, rel(s.root, log), excerpt(log))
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
		var c string
		if s.db.QueryRow("SELECT cmd FROM gate WHERE name=?", name).Scan(&c) != nil {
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
			var d float64
			if err := s.db.QueryRow("SELECT COALESCE(max(ts),0) FROM events WHERE item_id=? AND kind='status' AND msg LIKE 'merged%'", it.ID).Scan(&d); err == nil && d > 0 {
				leads = append(leads, (d-it.Created)/3600)
			}
		}
		if len(leads) > 0 {
			sort.Float64s(leads)
			fmt.Printf("lead time (created→merged): median %.1fh, n=%d\n", leads[len(leads)/2], len(leads))
		}
		var c, f, b int
		check(s.db.QueryRow("SELECT count(*), COALESCE(sum(fixes),0), COALESCE(sum(status='blocked'),0) FROM tasks").Scan(&c, &f, &b))
		if c > 0 {
			fmt.Printf("tasks: %d, fix rounds: %d (%.2f/task), blocked now: %d\n", c, f, float64(f)/float64(c), b)
		}
		rows, err := s.db.Query("SELECT name, count(*), avg(ok), avg(secs) FROM (SELECT * FROM gate_runs ORDER BY id DESC LIMIT 200) GROUP BY name")
		check(err)
		for rows.Next() {
			var name string
			var cnt int
			var pass, secs float64
			check(rows.Scan(&name, &cnt, &pass, &secs))
			fmt.Printf("gate %-13s runs=%-4d %s  avg=%.0fs\n", name, cnt, st(passColor(pass), fmt.Sprintf("pass=%.0f%%", pass*100)), secs)
		}
		rows.Close()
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
	rows, err := s.db.Query(`SELECT agent, count(*), sum(cost_usd), avg(secs),
		avg(input_tokens+cache_read+cache_creation), avg(output_tokens) FROM agent_runs GROUP BY agent ORDER BY agent`)
	check(err)
	type agentLine struct{ agent, line string }
	var lines []agentLine
	tools := map[string]map[string]int{}
	runs := map[string]int{}
	for rows.Next() {
		var agent string
		var cnt int
		var cost, secs, in, out float64
		check(rows.Scan(&agent, &cnt, &cost, &secs, &in, &out))
		lines = append(lines, agentLine{agent, fmt.Sprintf("agent %-16s runs=%d cost=$%.2f avg=%.0fs in=%.0fk out=%.1fk", agent, cnt, cost, secs, in/1000, out/1000)})
		runs[agent] = cnt
	}
	rows.Close()
	rows, err = s.db.Query(`SELECT agent, COALESCE(tools,'') FROM agent_runs`)
	check(err)
	for rows.Next() {
		var agent, ts string
		check(rows.Scan(&agent, &ts))
		for _, p := range strings.Fields(ts) {
			name, n, _ := strings.Cut(p, ":")
			c, _ := strconv.Atoi(n)
			if tools[agent] == nil {
				tools[agent] = map[string]int{}
			}
			tools[agent][name] += c
		}
	}
	rows.Close()
	for _, l := range lines {
		fmt.Println(l.line)
		if t := topTools(tools[l.agent], runs[l.agent], 3); t != "" {
			fmt.Println("  tools: " + t)
		}
	}
	rows, err = s.db.Query(`SELECT sum(r.cost_usd) FROM agent_runs r JOIN items i ON i.id=r.item_id
		WHERE i.status='merged' GROUP BY r.item_id`)
	check(err)
	var costs []float64
	var total float64
	for rows.Next() {
		var c float64
		check(rows.Scan(&c))
		costs = append(costs, c)
		total += c
	}
	rows.Close()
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
