package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	statuses = []string{"backlog", "ready", "building", "judging", "merging", "merged", "dropped"}
	taskRe   = regexp.MustCompile(`^[Tt]?(\d+)$`)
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
CREATE TABLE IF NOT EXISTS packet_refs(
  item_id INTEGER, task_n INTEGER, raw TEXT, path TEXT, start_line INTEGER DEFAULT 0, end_line INTEGER DEFAULT 0,
  symbol TEXT DEFAULT '', blob TEXT DEFAULT '', base_commit TEXT DEFAULT '');
`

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

// DB returns the underlying connection; factory keeps its own db/root
// pointing at the same conn.
func (s *Store) DB() *sql.DB { return s.db }

// Root returns the repository root the store was opened from.
func (s *Store) Root() string { return s.root }

func now() float64 { return float64(time.Now().UnixNano()) / 1e9 }

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func dbPath(root string) string { return filepath.Join(root, ".factory", "factory.db") }

func fid(n int) string { return fmt.Sprintf("%03d", n) }

func Open(root string, create bool) (*Store, error) {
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
	execSQL(schema),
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

// ---------------------------------------------------------------- exec/meta

func (s *Store) Exec(q string, args ...any) (sql.Result, error) {
	return s.db.Exec(q, args...)
}

func (s *Store) Meta(key string) (string, error) {
	var v string
	err := s.db.QueryRow("SELECT value FROM meta WHERE key=?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return v, nil
}

func (s *Store) SetMeta(key, val string) error {
	_, err := s.Exec("INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, val)
	return err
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

func (s *Store) Item(ref string) (Item, error) {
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

func (s *Store) Items(where string, args ...any) ([]Item, error) {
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

func (s *Store) ItemsWithStatus(sts []string) ([]Item, error) {
	in, args := inClause(sts)
	return s.Items("WHERE status IN "+in+" ORDER BY priority, id", args...)
}

func (s *Store) Event(itemID int, kind, msg string, n int) error {
	_, err := s.Exec("INSERT INTO events(ts,item_id,task_n,kind,msg) VALUES(?,?,?,?,?)", now(), itemID, n, kind, msg)
	return err
}

// ParseRequires validates a list of required item ids ("4, 006" or "4 6"; "-" or "" clears)
// and returns them sorted, deduped and comma-joined. Unknown ids and selfID are rejected.
func (s *Store) ParseRequires(selfID int, v string) (string, error) {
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

// UnmetRequires returns the ids in it.Requires whose item is not merged, ascending.
func (s *Store) UnmetRequires(it Item) []int {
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

// ItemStatus returns the status of item id.
func (s *Store) ItemStatus(id int) (string, error) {
	var status string
	if err := s.db.QueryRow("SELECT status FROM items WHERE id=?", id).Scan(&status); err != nil {
		return "", err
	}
	return status, nil
}

// DocRef is one docs row: a doc kind attached to a task (N is 0 for item docs).
type DocRef struct {
	Kind string
	N    int
}

// DocList returns the item's doc rows ordered by task_n, kind.
func (s *Store) DocList(itemID int) ([]DocRef, error) {
	rows, err := s.db.Query("SELECT kind, task_n FROM docs WHERE item_id=? ORDER BY task_n, kind", itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DocRef
	for rows.Next() {
		var d DocRef
		if err := rows.Scan(&d.Kind, &d.N); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// EventLog is one events row.
type EventLog struct {
	TS   float64
	N    int
	Kind string
	Msg  string
}

// RecentEvents returns the item's newest events (ORDER BY id DESC), capped at limit.
func (s *Store) RecentEvents(itemID, limit int) ([]EventLog, error) {
	rows, err := s.db.Query("SELECT ts, task_n, kind, msg FROM events WHERE item_id=? ORDER BY id DESC LIMIT ?", itemID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventLog
	for rows.Next() {
		var e EventLog
		if err := rows.Scan(&e.TS, &e.N, &e.Kind, &e.Msg); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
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

func (s *Store) Task(it Item, ref string) (Task, error) {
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

func (s *Store) Tasks(it Item) ([]Task, error) {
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

// MaxTaskN returns the highest task number for the item, 0 when it has none.
func (s *Store) MaxTaskN(itemID int) (int, error) {
	var max int
	if err := s.db.QueryRow("SELECT COALESCE(max(n),0) FROM tasks WHERE item_id=?", itemID).Scan(&max); err != nil {
		return 0, err
	}
	return max, nil
}

// TaskAt returns the task at exactly (itemID, n), sql.ErrNoRows when absent.
func (s *Store) TaskAt(itemID, n int) (Task, error) {
	return scanTask(s.db.QueryRow("SELECT "+taskCols+" FROM tasks WHERE item_id=? AND n=?", itemID, n))
}

func (s *Store) SetStatus(it Item, status, why string) error {
	if !contains(statuses, status) {
		return fmt.Errorf("bad status '%s' (one of: %s)", status, strings.Join(statuses, ", "))
	}
	if it.Status == status {
		return nil
	}
	if _, err := s.Exec("UPDATE items SET status=?, updated=? WHERE id=?", status, now(), it.ID); err != nil {
		return err
	}
	msg := status
	if why != "" {
		msg += " (" + why + ")"
	}
	return s.Event(it.ID, "status", msg, 0)
}

// ---------------------------------------------------------------- docs

func (s *Store) GetDoc(kind string, itemID, n int) (string, error) {
	var body string
	err := s.db.QueryRow("SELECT body FROM docs WHERE item_id=? AND task_n=? AND kind=?", itemID, n, kind).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return body, nil
}

func (s *Store) PutDoc(kind, body string, itemID, n int) error {
	_, err := s.Exec(`INSERT INTO docs(item_id,task_n,kind,body,updated) VALUES(?,?,?,?,?)
	        ON CONFLICT(item_id,task_n,kind) DO UPDATE SET body=excluded.body, updated=excluded.updated`,
		itemID, n, kind, body, now())
	return err
}
