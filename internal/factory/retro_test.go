package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetroDigest(t *testing.T) {
	s := newTestStore(t)
	s.putDoc("map", "line1\nline2", 0, 0)
	mapTs := s.docUpdated("map", 0, 0)
	if mapTs == 0 {
		t.Fatal("map docUpdated should be set")
	}
	it := addItem(s, "Retro thing")
	old := addItem(s, "Old merge")
	s.exec("UPDATE items SET status='merged', park_reason='flaky gate' WHERE id IN (?,?)", it.ID, old.ID)
	s.exec("INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')", mapTs+10, it.ID)
	s.exec("INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')", mapTs-10, old.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,fixes) VALUES(?,1,'a',2)", it.ID)
	s.putDoc("verify", "ok\n- [blocking] x\n- [minor] y\n- AC1: no item is marked [blocking] wrongly", it.ID, 1)
	ms := s.mergedSince(mapTs)
	if len(ms) != 1 || ms[0].ID != it.ID {
		t.Fatalf("mergedSince: %+v", ms)
	}
	d := retroDigest(s, mapTs)
	for _, want := range []string{"## Merged since", "Retro thing", "[blocking] x", "flaky gate", "## Fix rounds", "2 lines"} {
		if !strings.Contains(d, want) {
			t.Fatalf("digest missing %q:\n%s", want, d)
		}
	}
	if strings.Contains(d, "Old merge") || strings.Contains(d, "[minor]") || strings.Contains(d, "AC1") {
		t.Fatalf("digest has extra content:\n%s", d)
	}
}

func TestRetroCandidate(t *testing.T) {
	s := newTestStore(t)
	s.putDoc("map", "m", 0, 0)
	ts := s.docUpdated("map", 0, 0)
	if ts == 0 {
		t.Fatal("map docUpdated should be set")
	}
	addMerged := func() {
		it := addItem(s, "Merge thing")
		s.exec("UPDATE items SET status='merged' WHERE id=?", it.ID)
		s.exec("INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')", ts+10, it.ID)
	}
	for i := 0; i < 4; i++ {
		addMerged()
	}
	r := newRunner(s, 1)
	if r.retroCandidate() {
		t.Fatal("want no candidate at 4 merges (default 5)")
	}
	addMerged()
	if !r.retroCandidate() {
		t.Fatal("want candidate at 5 merges")
	}
	s.setCfg("retro_after", "0")
	if r.retroCandidate() {
		t.Fatal("want no candidate with retro_after off")
	}
	s.setCfg("retro_after", "5")
	if !r.retroCandidate() {
		t.Fatal("want candidate again with retro_after 5")
	}
	r.retroDone = true
	if r.retroCandidate() {
		t.Fatal("want no candidate once the retro ran this run")
	}
	r.retroDone = false
	r.running[retroItem.ID] = "retro"
	if r.inFlightCount() != 1 {
		t.Fatalf("inFlightCount = %d, want 1 with a running retro", r.inFlightCount())
	}
	if r.retroCandidate() {
		t.Fatal("want no candidate while a retro job runs")
	}
	delete(r.running, retroItem.ID)
	r2 := newRunner(newTestStore(t), 1)
	if r2.retroCandidate() {
		t.Fatal("want no candidate with no code map")
	}
}

func TestRetroJobUnchangedBumpsMap(t *testing.T) {
	s := newTestStore(t)
	os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755)
	t.Setenv("FACTORY_AGENT_CMD", "printf 'DECISION: unchanged\\nREASON: ok\\n'")
	s.putDoc("map", "m", 0, 0)
	s.exec("UPDATE docs SET updated=1 WHERE kind='map'")
	for i := 0; i < 5; i++ {
		it := addItem(s, "Merge thing")
		s.exec("UPDATE items SET status='merged' WHERE id=?", it.ID)
		s.exec("INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')", 2, it.ID)
	}
	out := captureStdout(t, func() { newRunner(s, 1).dryRun() })
	if !strings.Contains(out, "would run retro") {
		t.Fatalf("dry-run missing retro line:\n%s", out)
	}
	r := newRunner(s, 1)
	r.factoryWT = t.TempDir()
	r.retroJob()
	if s.docUpdated("map", 0, 0) <= 1 {
		t.Fatalf("map timestamp = %v, want bumped past 1 after DECISION: unchanged", s.docUpdated("map", 0, 0))
	}
}

func TestBriefRetro(t *testing.T) {
	s := newTestStore(t)
	s.putDoc("map", "## Packages\n- internal/factory", 0, 0)
	mapTs := s.docUpdated("map", 0, 0)
	s.putDoc("lessons", "- keep tests fast", 0, 0)
	it := addItem(s, "Retro thing")
	s.exec("UPDATE items SET status='merged' WHERE id=?", it.ID)
	s.exec("INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')", mapTs+10, it.ID)
	d := briefRetro(s)
	for _, want := range []string{
		"Retro brief", "## Merged since", "Retro thing", "internal/factory",
		"keep tests fast", "120 lines", "recurred",
		"factory write lessons --append", "DECISION: updated | unchanged",
	} {
		if !strings.Contains(d, want) {
			t.Fatalf("brief missing %q:\n%s", want, d)
		}
	}
}

func TestBriefRetroCommand(t *testing.T) {
	b, err := os.ReadFile("../../agents/factory-overseer.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "**retro**") {
		t.Fatalf("overseer agent missing **retro** job")
	}
	if !strings.Contains(commands["brief"].usage, "retro") {
		t.Fatalf("brief usage missing retro: %q", commands["brief"].usage)
	}
}

func TestShortStat(t *testing.T) {
	for in, want := range map[string]string{
		" 3 files changed, 40 insertions(+), 2 deletions(-)\n": " (3 files, +40/-2)",
		"1 file changed, 5 insertions(+)":                      " (1 file, +5/-0)",
		"1 file changed, 4 deletions(-)":                       " (1 file, +0/-4)",
		"":                                                     "",
		"garbage":                                              "",
	} {
		if got := shortStat(in); got != want {
			t.Errorf("shortStat(%q) = %q, want %q", in, got, want)
		}
	}
}
