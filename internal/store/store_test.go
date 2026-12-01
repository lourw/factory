package store

import (
	"strconv"
	"strings"
	"testing"
)

func TestOpenAndItemLookups(t *testing.T) {
	s, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatalf("Open(create) err = %v", err)
	}
	var v int
	if err := s.DB().QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if v != len(migrations) {
		t.Fatalf("user_version = %d, want %d", v, len(migrations))
	}

	if got, err := Open(t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "no factory db in") {
		t.Fatalf("Open(missing, false) err = %v, want it to contain \"no factory db in\"", err)
	} else if got != nil {
		t.Fatalf("Open(missing, false) store = %v, want nil", got)
	}

	res, err := s.Exec("INSERT INTO items(slug,title,status,created,updated) VALUES(?,?,?,?,?)", "alpha", "Alpha", "backlog", now(), now())
	if err != nil {
		t.Fatalf("insert item: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}

	byID, err := s.Item(strconv.FormatInt(id, 10))
	if err != nil {
		t.Fatalf("Item(by id) err = %v", err)
	}
	if byID.Slug != "alpha" {
		t.Fatalf("Item(by id).Slug = %q, want \"alpha\"", byID.Slug)
	}
	bySlug, err := s.Item("alpha")
	if err != nil {
		t.Fatalf("Item(by slug) err = %v", err)
	}
	if bySlug.ID != byID.ID {
		t.Fatalf("Item(by slug).ID = %d, want %d", bySlug.ID, byID.ID)
	}

	items, err := s.Items("WHERE status='backlog'")
	if err != nil {
		t.Fatalf("Items err = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("Items len = %d, want 1", len(items))
	}
	sts, err := s.ItemsWithStatus([]string{"backlog", "ready"})
	if err != nil {
		t.Fatalf("ItemsWithStatus err = %v", err)
	}
	if len(sts) != 1 {
		t.Fatalf("ItemsWithStatus len = %d, want 1", len(sts))
	}

	if _, err := s.Item("999"); err == nil || !strings.Contains(err.Error(), "no item '999'") {
		t.Fatalf("Item(\"999\") err = %v, want it to contain \"no item '999'\"", err)
	}

	if err := s.Event(1, "status", "ready", 0); err != nil {
		t.Fatalf("Event err = %v", err)
	}
	var n int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM events").Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if n != 1 {
		t.Fatalf("events rows = %d, want 1", n)
	}

	if err := s.SetMeta("k", "v"); err != nil {
		t.Fatalf("SetMeta err = %v", err)
	}
	got, err := s.Meta("k")
	if err != nil || got != "v" {
		t.Fatalf("Meta(k) = %q, %v, want \"v\", nil", got, err)
	}
	got, err = s.Meta("nope")
	if err != nil || got != "" {
		t.Fatalf("Meta(nope) = %q, %v, want \"\", nil", got, err)
	}
}

func TestTasksSetStatusAndDocs(t *testing.T) {
	s, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatalf("Open(create) err = %v", err)
	}
	if _, err := s.Exec("INSERT INTO items(slug,title,status,created,updated) VALUES(?,?,?,?,?)", "t4", "T4", "backlog", now(), now()); err != nil {
		t.Fatalf("insert item: %v", err)
	}
	it, err := s.Item("t4")
	if err != nil {
		t.Fatalf("Item(t4) err = %v", err)
	}

	if _, err := s.Exec("INSERT INTO tasks(item_id,n,title,status,updated) VALUES(?,?,?,?,?)", it.ID, 1, "Do it", "todo", now()); err != nil {
		t.Fatalf("insert task: %v", err)
	}
	tasks, err := s.Tasks(it)
	if err != nil {
		t.Fatalf("Tasks err = %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Do it" {
		t.Fatalf("Tasks = %+v, want 1 task titled \"Do it\"", tasks)
	}
	for _, ref := range []string{"T1", "1"} {
		if tk, err := s.Task(it, ref); err != nil || tk.N != 1 {
			t.Fatalf("Task(%q) = %+v, %v, want task N=1, nil", ref, tk, err)
		}
	}
	if _, err := s.Task(it, "T7"); err == nil || !strings.Contains(err.Error(), "no task T7 in 001") {
		t.Fatalf("Task(T7) err = %v, want it to contain \"no task T7 in 001\"", err)
	}

	if err := s.SetStatus(it, "ready", "why"); err != nil {
		t.Fatalf("SetStatus(ready) err = %v", err)
	}
	ready, err := s.Item("t4")
	if err != nil || ready.Status != "ready" {
		t.Fatalf("Item(t4).Status = %q, %v, want \"ready\", nil", ready.Status, err)
	}
	var n int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM events").Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if n != 1 {
		t.Fatalf("events rows = %d, want 1", n)
	}
	var kind, msg string
	if err := s.DB().QueryRow("SELECT kind,msg FROM events").Scan(&kind, &msg); err != nil {
		t.Fatalf("read event: %v", err)
	}
	if kind != "status" || msg != "ready (why)" {
		t.Fatalf("event = (%q, %q), want (\"status\", \"ready (why)\")", kind, msg)
	}

	if err := s.SetStatus(ready, "ready", ""); err != nil {
		t.Fatalf("SetStatus(ready again) err = %v", err)
	}
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM events").Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if n != 1 {
		t.Fatalf("events rows after unchanged SetStatus = %d, want 1", n)
	}

	if err := s.SetStatus(it, "bogus", ""); err == nil || !strings.Contains(err.Error(), "bad status") {
		t.Fatalf("SetStatus(bogus) err = %v, want it to contain \"bad status\"", err)
	}

	if err := s.PutDoc("spec", "BODY", it.ID, 0); err != nil {
		t.Fatalf("PutDoc err = %v", err)
	}
	body, err := s.GetDoc("spec", it.ID, 0)
	if err != nil || body != "BODY" {
		t.Fatalf("GetDoc(spec) = %q, %v, want \"BODY\", nil", body, err)
	}
	body, err = s.GetDoc("missing", it.ID, 0)
	if err != nil || body != "" {
		t.Fatalf("GetDoc(missing) = %q, %v, want \"\", nil", body, err)
	}
}
