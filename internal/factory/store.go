package factory

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value TEXT);
CREATE TABLE IF NOT EXISTS items(
  id INTEGER PRIMARY KEY, slug TEXT NOT NULL, title TEXT NOT NULL, kind TEXT DEFAULT 'feat',
  priority INTEGER DEFAULT 2, status TEXT DEFAULT 'backlog', base TEXT,
  created REAL, updated REAL);
CREATE TABLE IF NOT EXISTS tasks(
  item_id INTEGER, n INTEGER, title TEXT, covers TEXT DEFAULT '', deps TEXT DEFAULT '',
  status TEXT DEFAULT 'todo', sha TEXT, fixes INTEGER DEFAULT 0, note TEXT, updated REAL,
  PRIMARY KEY(item_id, n));
CREATE TABLE IF NOT EXISTS docs(
  item_id INTEGER DEFAULT 0, task_n INTEGER DEFAULT 0, kind TEXT, body TEXT, updated REAL,
  PRIMARY KEY(item_id, task_n, kind));
CREATE TABLE IF NOT EXISTS events(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER, task_n INTEGER DEFAULT 0, kind TEXT, msg TEXT);
CREATE TABLE IF NOT EXISTS gate(name TEXT PRIMARY KEY, cmd TEXT, ord INTEGER, known_failing INTEGER DEFAULT 0);
CREATE TABLE IF NOT EXISTS factory_tags(tag TEXT PRIMARY KEY, sha TEXT, item_id INTEGER DEFAULT 0);
CREATE TABLE IF NOT EXISTS gate_runs(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER DEFAULT 0, task_n INTEGER DEFAULT 0,
  name TEXT, ok INTEGER, secs REAL, log TEXT);
CREATE TABLE IF NOT EXISTS agent_runs(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER, label TEXT, agent TEXT, model TEXT DEFAULT '',
  secs REAL, cost_usd REAL DEFAULT 0, input_tokens INTEGER DEFAULT 0, output_tokens INTEGER DEFAULT 0,
  cache_read INTEGER DEFAULT 0, cache_creation INTEGER DEFAULT 0, turns INTEGER DEFAULT 0);
CREATE TABLE IF NOT EXISTS agent_sessions(id TEXT PRIMARY KEY, item_id INTEGER, label TEXT, ts REAL);
CREATE TABLE IF NOT EXISTS running_jobs(id INTEGER PRIMARY KEY, item_id INTEGER, label TEXT, agent TEXT, started REAL);
`

var (
	statuses     = []string{"backlog", "ready", "building", "judging", "merging", "merged", "dropped"}
	inFlight     = []string{"building", "judging", "merging"}
	openStatuses = []string{"backlog", "ready", "building", "judging", "merging"}
	kinds        = []string{"feat", "fix", "chore", "refactor", "perf", "test", "docs", "build", "ci"}
	nextStep     = map[string]string{
		"backlog":  "finish it with /factory-feature, then `factory ready %d`",
		"ready":    "`factory run`",
		"building": "`factory run` (in progress)",
		"judging":  "`factory run` (in progress)",
		"merging":  "`factory run` (in progress)",
		"merged":   "`factory review`, then `factory land`",
		"dropped":  "-",
	}
	taskStatuses = []string{"todo", "built", "failed", "verified", "blocked", "dropped"}
	mark         = map[string]string{"todo": "[ ]", "built": "[~]", "failed": "[-]", "verified": "[x]", "blocked": "[!]", "dropped": "[-]"}
	projectDocs  = set("map", "lessons")
	itemDocs     = set("spec", "merge-msg")
	taskDocs     = set("task", "report", "verify")
	templateFor  = map[string]string{"spec": "spec", "task": "task", "report": "report", "verify": "verify",
		"map": "map", "lessons": "lessons"}
	acRe   = regexp.MustCompile(`\*\*(AC\d+)\*\*\s*:?\s*(.+)`)
	taskRe = regexp.MustCompile(`^[Tt]?(\d+)$`)
)

type Item struct {
	ID, Priority, Slot                                            int
	Slug, Title, Kind, Status, Base, Scope, ParkReason, MergedSha string
	Requires                                                      string // comma-separated item ids, e.g. "4,6"
	Created, Updated                                              float64
	Rescopes                                                      int
}

type Task struct {
	ItemID, N, Fixes                       int
	Title, Covers, Deps, Status, Sha, Note string
	Updated                                float64
}

type Store struct {
	db   *sql.DB
	root string
}

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func now() float64 { return float64(time.Now().UnixNano()) / 1e9 }

func fid(n int) string { return fmt.Sprintf("%03d", n) }

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// findRoot returns the main repo root (shared by worktrees), else the cwd.
func findRoot() string {
	wd, _ := os.Getwd()
	if c, err := gitOut(wd, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		if filepath.Base(c) == ".git" {
			return filepath.Dir(c)
		}
		if top, err := gitOut(wd, "rev-parse", "--show-toplevel"); err == nil {
			return top
		}
	}
	return wd
}

func dbPath(root string) string { return filepath.Join(root, ".factory", "factory.db") }

func openStoreErr(root string, create bool) (*Store, error) {
	p := dbPath(root)
	if _, err := os.Stat(p); err != nil && !create {
		return nil, fmt.Errorf("no factory db in %s (run `factory init`)", root)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", p+"?_pragma=busy_timeout(15000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	st := &Store{db, root}
	if err := st.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return st, nil
}

// migration is one schema step. PRAGMA user_version counts the steps applied.
// Steps that existed before user_version (1..N today) must be idempotent: existing
// databases start at user_version 0 and run them all.
type migration func(tx *sql.Tx) error

func execSQL(q string) migration {
	return func(tx *sql.Tx) error {
		_, err := tx.Exec(q)
		return err
	}
}

// addColumn returns a step that adds the column only if the table lacks it.
func addColumn(table, col, def string) migration {
	return func(tx *sql.Tx) error {
		ok, err := hasColumn(tx, table, col)
		if err != nil || ok {
			return err
		}
		_, err = tx.Exec("ALTER TABLE " + table + " ADD COLUMN " + col + " " + def)
		return err
	}
}

var migrations = []migration{
	// 1: base schema
	execSQL(schema + refsSchema),
	// 2: items.scope
	addColumn("items", "scope", "TEXT DEFAULT ''"),
	// 3: items.park_reason
	addColumn("items", "park_reason", "TEXT DEFAULT ''"),
	// 4: items.merged_sha
	addColumn("items", "merged_sha", "TEXT DEFAULT ''"),
	// 5: items.slot
	addColumn("items", "slot", "INTEGER DEFAULT 0"),
	// 6: agent_runs.tools
	addColumn("agent_runs", "tools", "TEXT DEFAULT ''"),
	// 7: gate_runs.tree
	addColumn("gate_runs", "tree", "TEXT DEFAULT ''"),
	// 8: items.rerun_from
	addColumn("items", "rerun_from", "TEXT DEFAULT ''"),
	// 9: items.requires
	addColumn("items", "requires", "TEXT DEFAULT ''"),
	// 10: items.rescopes (item 044)
	addColumn("items", "rescopes", "INTEGER DEFAULT 0"),
	// 11: v1 statuses/kinds → v2
	execSQL(`UPDATE items SET status = CASE status
		WHEN 'spec-draft' THEN 'backlog' WHEN 'spec-approved' THEN 'backlog' WHEN 'plan-draft' THEN 'backlog'
		WHEN 'plan-approved' THEN 'ready' WHEN 'built' THEN 'judging' WHEN 'reviewed' THEN 'judging'
		WHEN 'done' THEN 'merged' ELSE status END;
	UPDATE items SET kind = CASE kind WHEN 'feature' THEN 'feat' WHEN 'bug' THEN 'fix' WHEN 'spike' THEN 'chore' ELSE kind END;
	INSERT INTO meta(key,value) VALUES('schema','2') ON CONFLICT(key) DO UPDATE SET value='2'`),
	// 12: the parked status is gone: resume parked items, retrying their blocked/failed tasks
	execSQL(`UPDATE tasks SET status='todo', fixes=0, note='' WHERE status IN ('blocked','failed') AND item_id IN (SELECT id FROM items WHERE status='parked');
	UPDATE items SET status='ready', park_reason='' WHERE status='parked'`),
}

// migrate upgrades databases created by older versions of factory.
func (s *Store) migrate() error {
	return s.runMigrations(migrations)
}

// runMigrations applies steps v..len(ms)-1, each in its own transaction,
// bumping PRAGMA user_version inside the same transaction so a failing step
// leaves the schema and user_version unchanged.
func (s *Store) runMigrations(ms []migration) error {
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	for i := v; i < len(ms); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if err = ms[i](tx); err == nil {
			_, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", i+1))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	return nil
}

func hasColumn(q interface {
	Query(string, ...any) (*sql.Rows, error)
}, table, col string) (bool, error) {
	rows, err := q.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var def any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &def, &pk); err != nil {
			return false, err
		}
		if name == col {
			return true, nil
		}
	}
	return false, rows.Err()
}

// configKeys are the per-project settings for `factory internal config`.
var configKeys = map[string]string{
	"worktree_root":          "where feature worktrees live (default $XDG_DATA_HOME/factory/worktrees/<project>-<hash>; relative paths are from the repo root)",
	"cache_dir":              "persistent per-project cache, exposed as {cache} / FACTORY_CACHE (default <repo>/.factory/cache)",
	"post_land":              "command run in the main checkout after `factory land` (FACTORY_LANDED_RANGE is set)",
	"remote":                 "remote for `factory land --push` (default origin)",
	"main_branch":            "the branch factory integrates from and lands to (default main, master, or the current branch)",
	"backend":                "opencode | claude: which CLI runs agent jobs (default opencode)",
	"claude_model":           "model for the claude backend (default opus)",
	"claude_model_overseer":  "model for the overseer on the claude backend (default: claude_model)",
	"claude_model_builder":   "model for the builder on the claude backend (default: claude_model)",
	"claude_model_verifier":  "model for the verifier on the claude backend (default: claude_model)",
	"claude_effort":          "reasoning effort for the claude backend: low | medium | high | xhigh | max (default: not passed)",
	"claude_effort_overseer": "effort for the overseer on the claude backend (default: claude_effort)",
	"claude_effort_builder":  "effort for the builder on the claude backend (default: claude_effort)",
	"claude_effort_verifier": "effort for the verifier on the claude backend (default: claude_effort)",
	"gate_cache":             "on | off: skip gate checks that already passed on an identical tree + command (default on)",
	"claude_max_usd":         "per-job spend cap for the claude backend (claude --max-budget-usd; default none)",
	"plan_backlog":           "on | off: during factory run, plan backlog items with a free slot and ready them (default on)",
	"retro_after":            "during factory run, refresh the code map and lessons with an overseer job once this many items merged since the map was saved (default 5, 0 off)",
	"reload":                 "on | off: re-exec factory run into a newly installed version once running jobs finish (default on)",
}

func (s *Store) cfg(key, def string) string {
	k := "cfg." + key
	if key == "main_branch" {
		k = key
	}
	if v := s.meta(k); v != "" {
		return v
	}
	return def
}

func (s *Store) setCfgErr(key, val string) error {
	k := "cfg." + key
	if key == "main_branch" {
		k = key
	}
	if val == "" || val == "-" {
		_, err := s.execErr("DELETE FROM meta WHERE key=?", k)
		return err
	}
	return s.setMetaErr(k, val)
}

func (s *Store) meta(key string) string {
	var v string
	s.db.QueryRow("SELECT value FROM meta WHERE key=?", key).Scan(&v)
	return v
}

func (s *Store) setMetaErr(key, val string) error {
	_, err := s.execErr("INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, val)
	return err
}

func (s *Store) execErr(q string, args ...any) (sql.Result, error) {
	return s.db.Exec(q, args...)
}

// ---------------------------------------------------------------- items

const itemCols = "id,slug,title,kind,priority,status,COALESCE(base,''),COALESCE(created,0),COALESCE(updated,0)," +
	"COALESCE(scope,''),COALESCE(park_reason,''),COALESCE(merged_sha,''),COALESCE(slot,0),COALESCE(requires,''),COALESCE(rescopes,0)"

type scanner interface{ Scan(...any) error }

func scanItem(r scanner) (Item, error) {
	var it Item
	err := r.Scan(&it.ID, &it.Slug, &it.Title, &it.Kind, &it.Priority, &it.Status, &it.Base, &it.Created, &it.Updated,
		&it.Scope, &it.ParkReason, &it.MergedSha, &it.Slot, &it.Requires, &it.Rescopes)
	return it, err
}

// parseRequires validates a list of required item ids ("4, 006" or "4 6"; "-" or "" clears)
// and returns them sorted, deduped and comma-joined. Unknown ids and selfID are rejected.
func parseRequires(s *Store, selfID int, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || v == "-" {
		return "", nil
	}
	seen := map[int]bool{}
	var ids []int
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		n, err := strconv.Atoi(f)
		if err != nil {
			return "", fmt.Errorf("bad required item id %q", f)
		}
		if n == selfID {
			return "", fmt.Errorf("item %d cannot require itself", n)
		}
		var one int
		if s.db.QueryRow("SELECT 1 FROM items WHERE id=?", n).Scan(&one) != nil {
			return "", fmt.Errorf("no item %d", n)
		}
		if !seen[n] {
			seen[n] = true
			ids = append(ids, n)
		}
	}
	sort.Ints(ids)
	out := make([]string, len(ids))
	for i, n := range ids {
		out[i] = strconv.Itoa(n)
	}
	return strings.Join(out, ","), nil
}

// unmetRequires returns the ids in it.Requires whose item is not merged, ascending.
func (s *Store) unmetRequires(it Item) []int {
	var unmet []int
	for _, f := range strings.Split(it.Requires, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil {
			continue
		}
		var st string
		if s.db.QueryRow("SELECT status FROM items WHERE id=?", n).Scan(&st) != nil || st != "merged" {
			unmet = append(unmet, n)
		}
	}
	sort.Ints(unmet)
	return unmet
}

func (s *Store) itemErr(ref string) (Item, error) {
	ref = strings.TrimSpace(ref)
	if n, err := strconv.Atoi(ref); err == nil {
		if it, err := scanItem(s.db.QueryRow("SELECT "+itemCols+" FROM items WHERE id=?", n)); err == nil {
			return it, nil
		}
	}
	if it, err := scanItem(s.db.QueryRow("SELECT "+itemCols+" FROM items WHERE slug=?", ref)); err == nil {
		return it, nil
	}
	return Item{}, fmt.Errorf("no item '%s'", ref)
}

func (s *Store) itemsErr(where string, args ...any) ([]Item, error) {
	rows, err := s.db.Query("SELECT "+itemCols+" FROM items "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func inClause(xs []string) (string, []any) {
	args := make([]any, len(xs))
	for i, x := range xs {
		args[i] = x
	}
	return "(" + strings.TrimSuffix(strings.Repeat("?,", len(xs)), ",") + ")", args
}

func (s *Store) itemsWithStatusErr(sts []string) ([]Item, error) {
	in, args := inClause(sts)
	return s.itemsErr("WHERE status IN "+in+" ORDER BY priority, id", args...)
}

func (s *Store) eventErr(itemID int, kind, msg string, n int) error {
	_, err := s.execErr("INSERT INTO events(ts,item_id,task_n,kind,msg) VALUES(?,?,?,?,?)", now(), itemID, n, kind, msg)
	return err
}

// lastEvent returns the newest message of kind for an item and how many such events exist.
func (s *Store) lastEvent(itemID int, kind string) (msg string, n int) {
	s.db.QueryRow(`SELECT COUNT(*), COALESCE((SELECT msg FROM events WHERE item_id=? AND kind=? ORDER BY id DESC LIMIT 1),'')
		FROM events WHERE item_id=? AND kind=?`, itemID, kind, itemID, kind).Scan(&n, &msg)
	return msg, n
}

// recordAgentRun stores the duration, cost and token usage of one agent job.
// tools is a count summary like "Bash:9 Read:5".
func (s *Store) recordAgentRunErr(itemID int, label, agent, model string, secs float64, u agentUsage, tools string) error {
	_, err := s.execErr(`INSERT INTO agent_runs(ts,item_id,label,agent,model,secs,cost_usd,input_tokens,output_tokens,
  cache_read,cache_creation,turns,tools) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now(), itemID, label, agent, model, secs, u.Cost, u.In, u.Out, u.CacheRead, u.CacheCreate, u.Turns, tools)
	return err
}

// addAgentSession records a live agent session so an interrupted run's leftovers can be deleted later.
func (s *Store) addAgentSessionErr(id string, itemID int, label string) error {
	_, err := s.execErr("INSERT OR REPLACE INTO agent_sessions(id,item_id,label,ts) VALUES(?,?,?,?)", id, itemID, label, now())
	return err
}

// removeAgentSession forgets a session once it has been deleted.
func (s *Store) removeAgentSessionErr(id string) error {
	_, err := s.execErr("DELETE FROM agent_sessions WHERE id=?", id)
	return err
}

// agentSessions lists the recorded session ids, oldest first.
func (s *Store) agentSessionsErr() ([]string, error) {
	rows, err := s.db.Query("SELECT id FROM agent_sessions ORDER BY ts, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// runningJob is one agent job currently running under factory run.
type runningJob struct {
	ItemID       int
	Label, Agent string
	Started      float64
}

// addRunningJob records a started agent job and returns its row id.
func (s *Store) addRunningJobErr(itemID int, label, agent string) (int64, error) {
	res, err := s.db.Exec("INSERT INTO running_jobs(item_id,label,agent,started) VALUES(?,?,?,?)",
		itemID, label, agent, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// removeRunningJob forgets a job once its process has ended.
func (s *Store) removeRunningJobErr(id int64) error {
	_, err := s.execErr("DELETE FROM running_jobs WHERE id=?", id)
	return err
}

// runningJobs lists the running jobs ordered by item id, then start time.
func (s *Store) runningJobsErr() ([]runningJob, error) {
	rows, err := s.db.Query("SELECT item_id,label,agent,started FROM running_jobs ORDER BY item_id, started")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []runningJob
	for rows.Next() {
		var j runningJob
		if err := rows.Scan(&j.ItemID, &j.Label, &j.Agent, &j.Started); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// clearRunningJobs removes every recorded job (leftovers from a dead run).
func (s *Store) clearRunningJobsErr() error {
	_, err := s.execErr("DELETE FROM running_jobs")
	return err
}

func (s *Store) setStatusErr(it Item, status, why string) error {
	if !contains(statuses, status) {
		return fmt.Errorf("bad status '%s' (one of: %s)", status, strings.Join(statuses, ", "))
	}
	if it.Status == status {
		return nil
	}
	if _, err := s.execErr("UPDATE items SET status=?, updated=? WHERE id=?", status, now(), it.ID); err != nil {
		return err
	}
	msg := status
	if why != "" {
		msg += " (" + why + ")"
	}
	return s.eventErr(it.ID, "status", msg, 0)
}

func branchName(it Item) string { return fmt.Sprintf("factory-wip/%s-%s", fid(it.ID), it.Slug) }

func next(it Item) string {
	f := nextStep[it.Status]
	if !strings.Contains(f, "%") {
		return f
	}
	return fmt.Sprintf(f, it.ID)
}

// waitingNote explains why a ready item with unmet requirements has not started.
// It returns "" when nothing is outstanding, a blocked note when a requirement
// is parked or dropped, and a waiting note otherwise.
func waitingNote(s *Store, it Item) string {
	u := s.unmetRequires(it)
	if len(u) == 0 {
		return ""
	}
	for _, id := range u {
		var status string
		if s.db.QueryRow("SELECT status FROM items WHERE id=?", id).Scan(&status) == nil &&
			(status == "parked" || status == "dropped") {
			return fmt.Sprintf("blocked: requires %s %s", status, fid(id))
		}
	}
	return "waits on " + fids(u) + " (starts automatically once they merge)"
}

// nextFor is next with git context: a merged item is done once main contains it.
func nextFor(s *Store, it Item) string {
	if it.Status == "ready" {
		if w := waitingNote(s, it); w != "" {
			return w
		}
	}
	if it.Status == "backlog" {
		if strings.HasPrefix(it.ParkReason, "planner:") {
			reason := strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "planner:"))
			return fmt.Sprintf("needs you: %s; edit the spec, then `factory set %d --replan`", reason, it.ID)
		}
		if strings.HasPrefix(it.ParkReason, "needs you:") {
			reason := strings.TrimSpace(strings.TrimPrefix(it.ParkReason, "needs you:"))
			return fmt.Sprintf("needs you: %s; inspect the worktree (`factory show %d`), then `factory set %d --replan`", reason, it.ID, it.ID)
		}
		if s.cfg("plan_backlog", "on") != "off" && it.Title != "" {
			return "`factory run` plans it (or finish it with /factory-feature)"
		}
	}
	if it.Status != "merged" {
		return next(it)
	}
	mb, err := mainBranchErr(s)
	if err != nil {
		return next(it)
	}
	if isAncestor(s.root, it.MergedSha, mb) {
		return "-"
	}
	return next(it)
}

// ---------------------------------------------------------------- tasks

const taskCols = "item_id,n,title,covers,deps,status,COALESCE(sha,''),fixes,COALESCE(note,''),COALESCE(updated,0)"

func scanTask(r scanner) (Task, error) {
	var t Task
	err := r.Scan(&t.ItemID, &t.N, &t.Title, &t.Covers, &t.Deps, &t.Status, &t.Sha, &t.Fixes, &t.Note, &t.Updated)
	return t, err
}

func taskNErr(ref string) (int, error) {
	m := taskRe.FindStringSubmatch(strings.TrimSpace(ref))
	if m == nil {
		return 0, fmt.Errorf("bad task ref '%s' (use T3 or 3)", ref)
	}
	n, _ := strconv.Atoi(m[1])
	return n, nil
}

func (s *Store) taskErr(it Item, ref string) (Task, error) {
	n, err := taskNErr(ref)
	if err != nil {
		return Task{}, err
	}
	t, err := scanTask(s.db.QueryRow("SELECT "+taskCols+" FROM tasks WHERE item_id=? AND n=?", it.ID, n))
	if err != nil {
		return Task{}, fmt.Errorf("no task T%d in %s", n, fid(it.ID))
	}
	return t, nil
}

func (s *Store) tasksErr(it Item) ([]Task, error) {
	rows, err := s.db.Query("SELECT "+taskCols+" FROM tasks WHERE item_id=? ORDER BY n", it.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func progress(ts []Task) string {
	if len(ts) == 0 {
		return "-"
	}
	v, b := 0, 0
	for _, t := range ts {
		switch t.Status {
		case "verified":
			v++
		case "blocked":
			b++
		}
	}
	out := fmt.Sprintf("%d/%d", v, len(ts))
	if b > 0 {
		out += fmt.Sprintf(" !%d", b)
	}
	return out
}

// refreshItemStatusErr keeps the item status consistent with its tasks:
// building with every task verified → judging; judging/merging with an unverified task → building.
func (s *Store) refreshItemStatusErr(itemID int) error {
	it, err := s.itemErr(strconv.Itoa(itemID))
	if err != nil {
		return err
	}
	ts, err := s.tasksErr(it)
	if err != nil {
		return err
	}
	all := allVerified(ts)
	switch {
	case it.Status == "building" && all:
		return s.setStatusErr(it, "judging", "all tasks verified")
	case (it.Status == "judging" || it.Status == "merging") && !all:
		return s.setStatusErr(it, "building", "tasks reopened")
	}
	return nil
}

// markRerunErr sends task n, and every built/verified task whose commit descends from
// task n's commit, back to todo; judging items return to building. rerun_from
// records the parent of task n's commit. Returns the affected task numbers.
func (s *Store) markRerunErr(it Item, n int, why string) ([]int, error) {
	ts, err := s.tasksErr(it)
	if err != nil {
		return nil, err
	}
	var tn Task
	for _, t := range ts {
		if t.N == n {
			tn = t
		}
	}
	dir := featureWorktree(s, it)
	hasGit := tn.Sha != "" && dirExists(dir)
	var affected []int
	for _, t := range ts {
		switch {
		case t.N == n:
		case t.Sha == "" || (t.Status != "built" && t.Status != "verified"):
			continue
		case hasGit:
			if _, err := gitOut(dir, "merge-base", "--is-ancestor", tn.Sha, t.Sha); err != nil {
				continue
			}
		case t.N < n:
			continue
		}
		affected = append(affected, t.N)
		if _, err := s.execErr("UPDATE tasks SET status='todo', sha='', fixes=0, updated=? WHERE item_id=? AND n=?", now(), it.ID, t.N); err != nil {
			return nil, err
		}
	}
	if hasGit {
		if from, err := gitOut(dir, "rev-parse", tn.Sha+"^"); err == nil {
			if _, err := s.execErr("UPDATE items SET rerun_from=? WHERE id=?", from, it.ID); err != nil {
				return nil, err
			}
		}
	}
	if err := s.eventErr(it.ID, "task", "rerun: "+why+" ("+taskList(affected)+")", n); err != nil {
		return nil, err
	}
	if it.Status == "judging" {
		if err := s.setStatusErr(it, "building", "rerun: "+why); err != nil {
			return nil, err
		}
	}
	return affected, nil
}

func taskList(ns []int) string {
	var names []string
	for _, a := range ns {
		names = append(names, fmt.Sprintf("T%d", a))
	}
	return strings.Join(names, ", ")
}

func (s *Store) rerunFrom(itemID int) string {
	var v string
	s.db.QueryRow("SELECT COALESCE(rerun_from,'') FROM items WHERE id=?", itemID).Scan(&v)
	return v
}

// isNeedsYou reports whether an item is waiting on a human: a backlog item whose
// note starts with "needs you:".
func isNeedsYou(it Item) bool {
	return it.Status == "backlog" && strings.HasPrefix(it.ParkReason, "needs you:")
}

// needsYou frees an item's slot (worktree kept, see parkWorktree) and puts it back in
// backlog with a "needs you:" note; backlog planning skips it until the note is cleared.
func (s *Store) needsYouErr(it Item, reason string) error {
	parkWorktree(s, it)
	if _, err := s.execErr("UPDATE items SET park_reason=?, slot=0 WHERE id=?", "needs you: "+reason, it.ID); err != nil {
		return err
	}
	return s.setStatusErr(it, "backlog", "needs you: "+reason)
}

// ---------------------------------------------------------------- docs

func (s *Store) getDoc(kind string, itemID, n int) string {
	var body string
	err := s.db.QueryRow("SELECT body FROM docs WHERE item_id=? AND task_n=? AND kind=?", itemID, n, kind).Scan(&body)
	if err != nil {
		return ""
	}
	return body
}

// docUpdated is the doc's last save time (unix secs), or 0 if absent.
func (s *Store) docUpdated(kind string, itemID, n int) float64 {
	var ts float64
	if s.db.QueryRow("SELECT COALESCE(updated,0) FROM docs WHERE item_id=? AND task_n=? AND kind=?", itemID, n, kind).Scan(&ts) != nil {
		return 0
	}
	return ts
}

// mergedSince lists merged items whose latest merge status event is after ts.
func (s *Store) mergedSinceErr(ts float64) ([]Item, error) {
	return s.itemsErr(`WHERE status='merged' AND (SELECT max(ts) FROM events e
	  WHERE e.item_id=items.id AND e.kind='status' AND e.msg LIKE 'merged%') > ? ORDER BY id`, ts)
}

func (s *Store) putDocErr(kind, body string, itemID, n int) error {
	_, err := s.execErr(`INSERT INTO docs(item_id,task_n,kind,body,updated) VALUES(?,?,?,?,?)
	        ON CONFLICT(item_id,task_n,kind) DO UPDATE SET body=excluded.body, updated=excluded.updated`,
		itemID, n, kind, body, now())
	return err
}

type AC struct{ ID, Text string }

func parseACs(spec string) []AC {
	var out []AC
	seen := map[string]bool{}
	for _, line := range strings.Split(spec, "\n") {
		if m := acRe.FindStringSubmatch(line); m != nil && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, AC{m[1], strings.TrimSpace(m[2])})
		}
	}
	return out
}

func splitList(s string) []string {
	var out []string
	for _, x := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func normTaskListErr(s string) (string, error) {
	var out []string
	for _, d := range splitList(s) {
		n, err := taskNErr(d)
		if err != nil {
			return "", err
		}
		out = append(out, fmt.Sprintf("T%d", n))
	}
	return strings.Join(out, ","), nil
}

func ago(ts float64) string {
	if ts == 0 {
		return "-"
	}
	d := now() - ts
	for _, u := range []struct {
		s   string
		sec float64
	}{{"d", 86400}, {"h", 3600}, {"m", 60}} {
		if d >= u.sec {
			return fmt.Sprintf("%d%s", int(d/u.sec), u.s)
		}
	}
	return "now"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// ---------------------------------------------------------------- registry

func dataDir() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "factory")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "factory")
}

func registryPath() string { return filepath.Join(dataDir(), "projects.txt") }

func registry() []string {
	b, err := os.ReadFile(registryPath())
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func writeRegistryErr(paths []string) error {
	if err := os.MkdirAll(dataDir(), 0o755); err != nil {
		return err
	}
	body := strings.Join(paths, "\n")
	if body != "" {
		body += "\n"
	}
	return os.WriteFile(registryPath(), []byte(body), 0o644)
}

func registerErr(root string) error {
	paths := registry()
	if !contains(paths, root) {
		return writeRegistryErr(append(paths, root))
	}
	return nil
}
