package factory

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestHistoryRoundTrip(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Round trip")
	s.putDoc("spec", "the spec", it.ID, 0)
	s.putDoc("task", "task one\n", it.ID, 1)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,?,?,?)", it.ID, 1, "do it", "done")
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?)", now(), it.ID, "a", "x", 10.0, 1.25, 100, 20)
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?)", now(), it.ID, "b", "x", 5.0, 0.5, 50, 10)
	s.event(it.ID, "note", "hello", 1)
	dir := t.TempDir()
	if err := historyWriteItem(s, it, dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".factory", "history", "_project"), 0o755); err != nil {
		t.Fatal(err)
	}
	s2 := newTestStore(t)
	imp, skip, err := historyImportItems(s2, dir)
	if err != nil || imp != 1 || skip != 0 {
		t.Fatalf("import: %d %d %v", imp, skip, err)
	}
	got := s2.item(strconv.Itoa(it.ID))
	if got.ID != it.ID || got.Title != it.Title || got.Status != "merged" || got.MergedSha != "" {
		t.Fatalf("bad item: %+v", got)
	}
	if ts := s2.tasks(got); len(ts) != 1 || ts[0].Title != "do it" || ts[0].Status != "done" {
		t.Fatalf("bad tasks: %+v", ts)
	}
	if d := s2.getDoc("spec", it.ID, 0); strings.TrimSpace(d) != "the spec" {
		t.Fatalf("spec: %q", d)
	}
	if d := s2.getDoc("task", it.ID, 1); d != "task one\n" {
		t.Fatalf("task doc: %q", d)
	}
	if runs, cost, _ := itemUsage(s2, it.ID, now()); runs != 1 || cost != 1.75 {
		t.Fatalf("usage: %d %v", runs, cost)
	}
	var nev int
	if err := s2.db.QueryRow("SELECT count(*) FROM events WHERE item_id=? AND kind='note' AND msg='hello'", it.ID).Scan(&nev); err != nil || nev != 1 {
		t.Fatalf("events: %d %v", nev, err)
	}
	imp, skip, err = historyImportItems(s2, dir)
	if err != nil || imp != 0 || skip != 1 {
		t.Fatalf("reimport: %d %d %v", imp, skip, err)
	}
}

// The export's usage.input_tokens must be sum(input_tokens) only: cache_read
// and cache_creation columns are excluded, as in the original export query.
func TestHistoryExportInputTokensExcludesCache(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Cache tokens")
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens,cache_read,cache_creation) VALUES(?,?,?,?,?,?,?,?,?,?)",
		now(), it.ID, "a", "x", 10.0, 1.25, 1500, 20, 50000, 300)
	dir := t.TempDir()
	if err := historyWriteItem(s, it, dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(historyItemDir(dir, it), "item.json"))
	if err != nil {
		t.Fatal(err)
	}
	var h historyItem
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	if h.Usage.InputTokens != 1500 || h.Usage.OutputTokens != 20 {
		t.Fatalf("exported usage must exclude cache tokens: %+v", h.Usage)
	}
}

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
