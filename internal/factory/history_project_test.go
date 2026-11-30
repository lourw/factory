package factory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoryWriteProject(t *testing.T) {
	s := newTestStore(t)
	s.putDoc("map", "# map\n", 0, 0)
	s.exec("INSERT INTO gate(name, cmd, ord, known_failing) VALUES('test','go test ./...',0,1)")
	s.setCfg("post_land", "echo hi")
	s.setCfg("worktree_root", "/tmp/x")
	s.setMeta("env.SECRET", "shh")

	dir := t.TempDir()
	if err := historyWriteProject(s, dir); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(dir, ".factory", "history", "_project")
	if _, err := os.Stat(filepath.Join(d, "map.md")); err != nil {
		t.Errorf("map.md missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(d, "lessons.md")); !os.IsNotExist(err) {
		t.Errorf("lessons.md should not exist: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(d, "gate.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gates []historyGate
	if err := json.Unmarshal(b, &gates); err != nil {
		t.Fatal(err)
	}
	if len(gates) != 1 || !gates[0].KnownFailing || gates[0].Name != "test" || gates[0].Cmd != "go test ./..." {
		t.Errorf("gate.json = %+v", gates)
	}
	b, err = os.ReadFile(filepath.Join(d, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]string
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["post_land"] != "echo hi" {
		t.Errorf("config.json missing post_land: %v", cfg)
	}
	if _, ok := cfg["worktree_root"]; ok {
		t.Errorf("config.json has worktree_root: %v", cfg)
	}
	ents, err := os.ReadDir(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		b, _ := os.ReadFile(filepath.Join(d, e.Name()))
		if strings.Contains(string(b), "shh") {
			t.Errorf("%s leaks gate env value", e.Name())
		}
	}
}

func TestHistoryProjectRoundTrip(t *testing.T) {
	a := newTestStore(t)
	a.putDoc("map", "# map\n", 0, 0)
	a.exec("INSERT INTO gate(name, cmd, ord, known_failing) VALUES('test','go test ./...',0,1)")
	a.setCfg("post_land", "echo hi")
	dir := t.TempDir()
	if err := historyWriteProject(a, dir); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, ".factory", "history", "_project", "config.json")
	cfgJSON := `{"post_land":"echo hi","backend":"opencode","worktree_root":"/x","bogus":"y"}`
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	b := newTestStore(t)
	b.putDoc("lessons", "local", 0, 0)
	b.setCfg("backend", "claude")
	if _, err := historyImportProject(b, dir); err != nil {
		t.Fatal(err)
	}
	if got := b.getDoc("map", 0, 0); got != "# map\n" {
		t.Errorf("map = %q", got)
	}
	if got := b.getDoc("lessons", 0, 0); got != "local" {
		t.Errorf("lessons = %q", got)
	}
	var name, cmd string
	var kf int
	if err := b.db.QueryRow("SELECT name, cmd, known_failing FROM gate").Scan(&name, &cmd, &kf); err != nil {
		t.Fatal(err)
	}
	if name != "test" || cmd != "go test ./..." || kf != 1 {
		t.Errorf("gate = %s %q %d", name, cmd, kf)
	}
	if got := b.cfg("post_land", ""); got != "echo hi" {
		t.Errorf("post_land = %q", got)
	}
	if got := b.cfg("backend", ""); got != "claude" {
		t.Errorf("backend = %q", got)
	}
	if got := b.cfg("worktree_root", ""); got != "" {
		t.Errorf("worktree_root = %q", got)
	}
	if got := b.meta("cfg.bogus"); got != "" {
		t.Errorf("bogus = %q", got)
	}

	// Missing dir is a no-op.
	if ch, err := historyImportProject(b, t.TempDir()); err != nil || ch != nil {
		t.Errorf("missing dir: %v %v", ch, err)
	}
}
