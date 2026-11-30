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
	s.setCfg("tagging", "semver")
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
	if cfg["tagging"] != "semver" {
		t.Errorf("config.json missing tagging: %v", cfg)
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
