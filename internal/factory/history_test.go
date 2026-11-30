package factory

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryWriteItem(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Write history")
	s.putDoc("spec", "the spec", it.ID, 0)
	s.putDoc("task", "task one\n", it.ID, 1)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,?,?,?)", it.ID, 1, "do it", "done")
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?)", now(), it.ID, "a", "x", 10.0, 1.25, 100, 20)
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?)", now(), it.ID, "b", "x", 5.0, 0.5, 50, 10)
	s.event(it.ID, "note", "hello", 1)
	it.Status = "merged"
	dir := t.TempDir()
	if err := historyWriteItem(s, it, dir); err != nil {
		t.Fatal(err)
	}
	idir := historyItemDir(dir, it)
	first, err := os.ReadFile(filepath.Join(idir, "item.json"))
	if err != nil {
		t.Fatal(err)
	}
	var h historyItem
	if err := json.Unmarshal(first, &h); err != nil {
		t.Fatal(err)
	}
	if h.Version != 1 || h.Status != "merged" || h.Usage.Runs != 2 || h.Usage.CostUSD != 1.75 || len(h.Tasks) != 1 || len(h.Events) < 1 {
		t.Fatalf("bad item.json: %+v", h)
	}
	if h.Usage.InputTokens != 150 || h.Usage.OutputTokens != 30 || h.Usage.Secs != 15 {
		t.Fatalf("bad usage: %+v", h.Usage)
	}
	for name, want := range map[string]string{"spec.md": "the spec\n", "T1-task.md": "task one\n"} {
		b, err := os.ReadFile(filepath.Join(idir, name))
		if err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", name, b, err)
		}
	}
	stray := filepath.Join(idir, "stray.md")
	if err := os.WriteFile(stray, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := historyWriteItem(s, it, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stray); !os.IsNotExist(err) {
		t.Fatalf("stray file survived: %v", err)
	}
	second, _ := os.ReadFile(filepath.Join(idir, "item.json"))
	if !bytes.Equal(first, second) {
		t.Fatal("item.json not deterministic")
	}
}
