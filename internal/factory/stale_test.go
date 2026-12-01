package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// staleRepo is a throwaway git repo on `main` with a committed src/a.ts,
// so storeRefsErr can record real blob and base-commit values.
func staleRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	os.WriteFile(filepath.Join(dir, "src", "a.ts"), []byte(strings.Repeat("x\n", 200)), 0o644)
	if out, err := exec.Command("git", "-C", dir, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("add: %s", out)
	}
	if out, err := exec.Command("git", "-C", dir, "commit", "-qm", "init").CombinedOutput(); err != nil {
		t.Fatalf("commit: %s", out)
	}
	return dir
}

func TestPacketRefsRoundTrip(t *testing.T) {
	s := openStore(staleRepo(t), true)
	it := addItem(s, "Refs roundtrip")
	body := "## Read first (only these)\n- `src/a.ts:40-120`: why\n"
	if err := s.storeRefsErr(it.ID, 1, body); err != nil {
		t.Fatalf("storeRefsErr: %v", err)
	}
	refs, err := s.refsErr(it.ID, 1)
	if err != nil {
		t.Fatalf("refsErr: %v", err)
	}
	if len(refs) != 1 {
		t.Fatalf("want 1 ref, got %+v", refs)
	}
	r := refs[0]
	if r.ItemID != it.ID || r.TaskN != 1 || r.Path != "src/a.ts" || r.Start != 40 || r.End != 120 || r.Raw != "`src/a.ts:40-120`" {
		t.Fatalf("stored ref: %+v", r)
	}
	if r.Blob == "" || r.Base == "" {
		t.Fatalf("blob/base not set: %+v", r)
	}
	raw := newRaw(r, 42, 122)
	if err := s.UpdatePacketRef(it.ID, 1, r.Raw, raw, 42, 122, r.Blob, r.Base); err != nil {
		t.Fatalf("UpdatePacketRef: %v", err)
	}
	refs, err = s.refsErr(it.ID, 1)
	if err != nil {
		t.Fatalf("refsErr after update: %v", err)
	}
	if len(refs) != 1 || refs[0].Raw != raw || refs[0].Start != 42 || refs[0].End != 122 {
		t.Fatalf("want remapped ref %s 42-122, got %+v", raw, refs)
	}
	s.db.Close()
	if _, err := s.refsErr(it.ID, 1); err == nil {
		t.Fatal("refsErr on closed db: err = nil, want non-nil")
	}
}

func TestGateRowsOrder(t *testing.T) {
	s := newTestStore(t)
	s.exec("INSERT INTO gate(name,cmd,ord,known_failing) VALUES('z','cmd-z',2,0),('a','cmd-a',1,1),('b','cmd-b',1,0)")
	rows := s.gateRows()
	if len(rows) != 3 {
		t.Fatalf("want 3 rows, got %+v", rows)
	}
	want := []gateRow{{Name: "a", Cmd: "cmd-a", KnownFailing: true}, {Name: "b", Cmd: "cmd-b"}, {Name: "z", Cmd: "cmd-z"}}
	for i := range want {
		if rows[i] != want[i] {
			t.Fatalf("row %d: got %+v, want %+v", i, rows[i], want[i])
		}
	}
}
