package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func newTestDB(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatalf("Open(create) err = %v", err)
	}
	t.Cleanup(func() { s.DB().Close() })
	return s
}

func TestMigrateV1(t *testing.T) {
	s := newTestDB(t)
	if _, err := s.Exec("INSERT INTO items(slug,title,kind,status) VALUES('a','A','feature','plan-approved'),('b','B','bug','done')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("UPDATE meta SET value='1' WHERE key='schema'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("PRAGMA user_version=0"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(); err != nil {
		t.Fatal(err)
	}
	a, err := s.Item("1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Item("2")
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != "ready" || a.Kind != "feat" || b.Status != "merged" || b.Kind != "fix" {
		t.Fatalf("migration: %+v %+v", a, b)
	}
}

func TestRunMigrationsTransactional(t *testing.T) {
	s := newTestDB(t)
	var v int
	if err := s.DB().QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != len(migrations) {
		t.Fatalf("fresh db user_version = %d, want %d", v, len(migrations))
	}
	bad := func(tx *sql.Tx) error {
		if _, err := tx.Exec("ALTER TABLE items ADD COLUMN zz TEXT"); err != nil {
			return err
		}
		return errors.New("boom")
	}
	if err := s.runMigrations(append(migrations[:len(migrations):len(migrations)], bad)); err == nil {
		t.Fatal("want error from failing step")
	}
	if err := s.DB().QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != len(migrations) {
		t.Fatalf("user_version after failed step = %d, want %d", v, len(migrations))
	}
	if ok, err := hasColumn(s.DB(), "items", "zz"); err != nil || ok {
		t.Fatalf("failed step rolled back? zz present=%v err=%v", ok, err)
	}
	if err := s.runMigrations(migrations); err != nil {
		t.Fatalf("up-to-date db runs no steps: %v", err)
	}
}

func TestFreshAndV1SchemasMatch(t *testing.T) {
	// Literal v1 layout, hand-built so the test pins the real old schema
	// rather than whatever migrations currently say.
	const v1 = `
CREATE TABLE meta(key TEXT PRIMARY KEY, value TEXT);
CREATE TABLE items(
  id INTEGER PRIMARY KEY, slug TEXT NOT NULL, title TEXT NOT NULL, kind TEXT DEFAULT 'feat',
  priority INTEGER DEFAULT 2, status TEXT DEFAULT 'backlog', base TEXT,
  created REAL, updated REAL);
CREATE TABLE tasks(
  item_id INTEGER, n INTEGER, title TEXT, covers TEXT DEFAULT '', deps TEXT DEFAULT '',
  status TEXT DEFAULT 'todo', sha TEXT, fixes INTEGER DEFAULT 0, note TEXT, updated REAL,
  PRIMARY KEY(item_id, n));
CREATE TABLE docs(
  item_id INTEGER DEFAULT 0, task_n INTEGER DEFAULT 0, kind TEXT, body TEXT, updated REAL,
  PRIMARY KEY(item_id, task_n, kind));
CREATE TABLE events(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER, task_n INTEGER DEFAULT 0, kind TEXT, msg TEXT);
CREATE TABLE gate(name TEXT PRIMARY KEY, cmd TEXT, ord INTEGER, known_failing INTEGER DEFAULT 0);
CREATE TABLE gate_runs(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER DEFAULT 0, task_n INTEGER DEFAULT 0,
  name TEXT, ok INTEGER, secs REAL, log TEXT);
CREATE TABLE agent_runs(
  id INTEGER PRIMARY KEY, ts REAL, item_id INTEGER, label TEXT, agent TEXT, model TEXT DEFAULT '',
  secs REAL, cost_usd REAL DEFAULT 0, input_tokens INTEGER DEFAULT 0, output_tokens INTEGER DEFAULT 0,
  cache_read INTEGER DEFAULT 0, cache_creation INTEGER DEFAULT 0, turns INTEGER DEFAULT 0);
INSERT INTO meta VALUES('schema','1');
INSERT INTO items(slug,title,kind,status) VALUES('a','A','feature','plan-approved'),('b','B','bug','done');
`
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dbPath(root))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(v1); err != nil {
		t.Fatal(err)
	}
	db.Close()

	old, err := Open(root, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { old.DB().Close() })
	fresh, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fresh.DB().Close() })
	if got, want := schemaOf(t, old), schemaOf(t, fresh); !reflect.DeepEqual(got, want) {
		t.Fatalf("migrated v1 schema != fresh schema:\nv1+migrated: %v\nfresh:       %v", got, want)
	}
	a, err := old.Item("1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := old.Item("2")
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != "ready" || a.Kind != "feat" || b.Status != "merged" || b.Kind != "fix" {
		t.Fatalf("v1 rows not kept and mapped: %+v %+v", a, b)
	}
	for _, s := range []*Store{old, fresh} {
		var v int
		if err := s.DB().QueryRow("PRAGMA user_version").Scan(&v); err != nil {
			t.Fatal(err)
		}
		if v != len(migrations) {
			t.Fatalf("user_version = %d, want %d", v, len(migrations))
		}
	}
}

// schemaOf maps each table name to its PRAGMA table_info rows, one string per
// column (cid, name, type, notnull, dflt_value, pk) in cid order.
func schemaOf(t *testing.T, s *Store) map[string][]string {
	t.Helper()
	rows, err := s.DB().Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	rows.Close()
	out := make(map[string][]string, len(tables))
	for _, tb := range tables {
		cols, err := s.DB().Query("PRAGMA table_info(" + tb + ")")
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for cols.Next() {
			var cid, notnull, pk int
			var name, typ string
			var def any
			if err := cols.Scan(&cid, &name, &typ, &notnull, &def, &pk); err != nil {
				cols.Close()
				t.Fatal(err)
			}
			lines = append(lines, fmt.Sprint(cid, name, typ, notnull, def, pk))
		}
		err = cols.Err()
		cols.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[tb] = lines
	}
	return out
}

func TestMigrateParkedToReady(t *testing.T) {
	s := newTestDB(t)
	if _, err := s.Exec("INSERT INTO items(id,slug,title,kind,status,park_reason) VALUES(9,'p','P','feat','parked','x')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("INSERT INTO tasks(item_id,n,title,status,fixes,note) VALUES(9,1,'T1','blocked',2,'why')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("INSERT INTO tasks(item_id,n,title,status,fixes,note) VALUES(9,2,'T2','failed',1,'boom')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec("PRAGMA user_version=0"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(); err != nil {
		t.Fatal(err)
	}
	it, err := s.Item("9")
	if err != nil {
		t.Fatal(err)
	}
	if it.Status != "ready" || it.ParkReason != "" {
		t.Fatalf("item: status=%q park_reason=%q, want ready / empty", it.Status, it.ParkReason)
	}
	for _, n := range []int{1, 2} {
		var st, note string
		var fixes int
		if err := s.DB().QueryRow("SELECT status, fixes, note FROM tasks WHERE item_id=9 AND n=?", n).Scan(&st, &fixes, &note); err != nil {
			t.Fatal(err)
		}
		if st != "todo" || fixes != 0 || note != "" {
			t.Fatalf("task T%d: status=%q fixes=%d note=%q, want todo / 0 / empty", n, st, fixes, note)
		}
	}
}
