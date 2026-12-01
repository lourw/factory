package factory

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestSetReplanClearsNote(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Groom me")
	s.exec("UPDATE items SET park_reason='planner: x' WHERE id=?", it.ID)
	clearPlannerNote(s, it.ID)
	if got := s.item(strconv.Itoa(it.ID)).ParkReason; got != "" {
		t.Fatalf("park_reason = %q, want empty", got)
	}
}

func TestNeedsYou(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Rescope me")
	s.exec("UPDATE items SET status='building', rescopes=2 WHERE id=?", it.ID)
	it = s.item(strconv.Itoa(it.ID))
	s.needsYou(it, "x")
	got := s.item(strconv.Itoa(it.ID))
	if got.Status != "backlog" || got.ParkReason != "needs you: x" || got.Slot != 0 {
		t.Fatalf("got status=%q park_reason=%q slot=%d, want backlog / \"needs you: x\" / 0", got.Status, got.ParkReason, got.Slot)
	}
	if c, ok := newRunner(s, 1).groomCandidate(); ok && c.ID == got.ID {
		t.Fatalf("groomCandidate picked needs-you item %d", c.ID)
	}
	if nf := nextFor(s, got); !strings.Contains(nf, "needs you: x") {
		t.Fatalf("nextFor = %q, want the needs-you note", nf)
	}
	clearPlannerNote(s, got.ID)
	got = s.item(strconv.Itoa(got.ID))
	if got.ParkReason != "" || got.Rescopes != 0 {
		t.Fatalf("after clearPlannerNote: park_reason=%q rescopes=%d, want empty and 0", got.ParkReason, got.Rescopes)
	}
}

func TestSetReadyResumesNeedsYou(t *testing.T) {
	root := t.TempDir()
	s := openStore(root, true)
	it := addItem(s, "Resume me")
	s.exec("UPDATE items SET status='building', rescopes=2 WHERE id=?", it.ID)
	it = s.item(strconv.Itoa(it.ID))
	s.needsYou(it, "y")
	s.exec("INSERT INTO tasks(item_id,n,title,status,fixes,note) VALUES(?,1,'T1','blocked',1,'nope')", it.ID)
	t.Chdir(root) // cmdSet opens its own store via findRoot() → cwd
	cmdSet(parseArgs([]string{strconv.Itoa(it.ID), "--status", "ready"}, commands["set"].bools...))
	got := s.item(strconv.Itoa(it.ID))
	if got.Status != "ready" || got.ParkReason != "" || got.Rescopes != 0 {
		t.Fatalf("item: status=%q park_reason=%q rescopes=%d, want ready / empty / 0", got.Status, got.ParkReason, got.Rescopes)
	}
	var st, note string
	var fixes int
	if err := s.db.QueryRow("SELECT status, fixes, note FROM tasks WHERE item_id=? AND n=1", it.ID).Scan(&st, &fixes, &note); err != nil {
		t.Fatal(err)
	}
	if st != "todo" || fixes != 0 || note != "" {
		t.Fatalf("T1: status=%q fixes=%d note=%q, want todo / 0 / empty", st, fixes, note)
	}
}

func TestGroomCandidate(t *testing.T) {
	s := newTestStore(t)
	a := addItem(s, "Alpha")
	b := addItem(s, "Bravo")
	c := addItem(s, "Charlie")
	s.exec("UPDATE items SET priority=2 WHERE id=?", a.ID)
	s.exec("UPDATE items SET priority=1, park_reason='planner: unclear' WHERE id=?", b.ID)
	s.exec("UPDATE items SET priority=3 WHERE id=?", c.ID)
	r := newRunner(s, 2)
	if it, ok := r.groomCandidate(); !ok || it.ID != a.ID {
		t.Fatalf("candidate = %v %v, want a", it.ID, ok)
	}
	r.groomed[a.ID] = true
	if it, ok := r.groomCandidate(); !ok || it.ID != c.ID {
		t.Fatalf("candidate = %v %v, want c", it.ID, ok)
	}
	r.running[99] = "plan backlog"
	if _, ok := r.groomCandidate(); ok {
		t.Fatal("want no candidate while a plan backlog job runs")
	}
	delete(r.running, 99)
	s.setCfg("plan_backlog", "off")
	if _, ok := r.groomCandidate(); ok {
		t.Fatal("want no candidate with plan_backlog off")
	}
}

func TestSummaryPlannedAndNeedsYou(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Needs input")
	s.exec("UPDATE items SET park_reason='planner: which API?' WHERE id=?", it.ID)
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	r.planned = []string{"001 A"}
	r.summary()
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"planned (1):", "001 A", "needs you (1)", "which API?"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("summary missing %q:\n%s", want, b)
		}
	}
	if got := nextFor(s, s.item(strconv.Itoa(it.ID))); !strings.HasPrefix(got, "needs you: which API?") {
		t.Errorf("nextFor = %q", got)
	}
}

func TestSummaryDecided(t *testing.T) {
	got := decidedLines("## Assumptions\n- DECIDED: use JSON (simplest)\n- other")
	if len(got) != 1 || got[0] != "DECIDED: use JSON (simplest)" {
		t.Fatalf("decidedLines = %#v, want one line without the list marker", got)
	}
	s := newTestStore(t)
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	r.decided = []string{"007: DECIDED: use JSON"}
	r.summary()
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"decided for you (1)", "use JSON"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("summary missing %q:\n%s", want, b)
		}
	}
}

func TestGroomCandidateRespectsFeatureLimit(t *testing.T) {
	s := newTestStore(t)
	f1 := addItem(s, "Feature one")
	f2 := addItem(s, "Feature two")
	b := addItem(s, "Backlog")
	s.exec("UPDATE items SET status='merged' WHERE id=?", f2.ID)
	r := newRunner(s, 2)
	s.exec("UPDATE items SET status='building' WHERE id=?", f1.ID)
	if it, ok := r.groomCandidate(); !ok || it.ID != b.ID {
		t.Fatalf("candidate = %v %v, want backlog item with one feature in flight", it.ID, ok)
	}
	s.exec("UPDATE items SET status='judging' WHERE id=?", f2.ID)
	if _, ok := r.groomCandidate(); ok {
		t.Fatal("want no candidate with every slot in flight")
	}
	s.exec("UPDATE items SET status='merged' WHERE id=?", f2.ID)
	r.running[b.ID] = "plan backlog"
	if got := r.inFlightCount(); got != 2 {
		t.Fatalf("inFlightCount = %d, want 2 (one feature + planner)", got)
	}
	s.exec("UPDATE items SET status='ready' WHERE id=?", f2.ID)
	r.activate()
	if st := s.item(strconv.Itoa(f2.ID)).Status; st != "ready" {
		t.Fatalf("f2 status = %s, want ready while planner holds the second feature slot", st)
	}
}

func TestGroomJobRetriesIncompletePlanOnce(t *testing.T) {
	s := newTestStore(t)
	os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755)
	t.Setenv("FACTORY_AGENT_CMD", "printf 'DECISION: ready\\nREASON: ok\\n'")
	it := addItem(s, "Plan me") // no spec, so readyProblems fails
	r := newRunner(s, 1)
	r.factoryWT = t.TempDir()
	r.groomJob(it)
	got := s.item(strconv.Itoa(it.ID))
	if got.Status != "backlog" || got.ParkReason != "" {
		t.Fatalf("after first groom: status=%q park_reason=%q, want backlog / empty", got.Status, got.ParkReason)
	}
	msg, n := s.lastEvent(it.ID, "groom-rejected")
	if n != 1 {
		t.Fatalf("groom-rejected events = %d, want 1", n)
	}
	if !strings.Contains(msg, "no spec") {
		t.Fatalf("groom-rejected msg = %q, want the readyProblems", msg)
	}
	if b := briefGroom(s, got); !strings.Contains(b, "Previous attempt") || !strings.Contains(b, "no spec") {
		t.Fatalf("groom brief missing retry context:\n%s", b)
	}
	r.groomJob(got)
	if pr := s.item(strconv.Itoa(it.ID)).ParkReason; !strings.HasPrefix(pr, "planner:") {
		t.Fatalf("after second groom: park_reason=%q, want a planner: note", pr)
	}
}

func TestReadyWithoutPlanning(t *testing.T) {
	s := newTestStore(t)
	a := addItem(s, "Base")
	b := addItem(s, "Next")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x\n## Assumptions\n- Requires item "+strconv.Itoa(a.ID)+" merged", b.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'t','AC1','todo')", b.ID)
	r := newRunner(s, 1)
	if r.readyWithoutPlanning(b, false) {
		t.Fatal("want false while the todo task has no packet")
	}
	got := s.item(strconv.Itoa(b.ID))
	if got.Status != "backlog" {
		t.Fatalf("status = %q, want backlog", got.Status)
	}
	if got.Requires != strconv.Itoa(a.ID) {
		t.Fatalf("requires = %q, want %q", got.Requires, strconv.Itoa(a.ID))
	}
	if spec := s.getDoc("spec", b.ID, 0); strings.Contains(spec, "Requires item") {
		t.Fatalf("spec still has the Requires line:\n%s", spec)
	}
	s.putDoc("task", "## Goal\nx", b.ID, 1)
	if !r.readyWithoutPlanning(b, true) {
		t.Fatal("dry call = false, want true")
	}
	if st := s.item(strconv.Itoa(b.ID)).Status; st != "backlog" {
		t.Fatalf("after dry call: status = %q, want backlog", st)
	}
	if !r.readyWithoutPlanning(b, false) {
		t.Fatal("non-dry call = false, want true")
	}
	if st := s.item(strconv.Itoa(b.ID)).Status; st != "ready" {
		t.Fatalf("status = %q, want ready", st)
	}
	if r.readyWithoutPlanning(a, false) {
		t.Fatal("want false for an item with no spec")
	}
}

func TestDryRunReadiesPlannedBacklog(t *testing.T) {
	s := newTestStore(t)
	a := addItem(s, "Planned")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", a.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'T1','AC1','todo')", a.ID)
	s.putDoc("task", "## Goal\nx", a.ID, 1)
	b := addItem(s, "Unplanned")
	out := captureStdout(t, func() { newRunner(s, 1).dryRun() })
	wantLine := "  " + tag(s.item(strconv.Itoa(a.ID))) + " backlog   would ready (no planning)\n"
	if !strings.Contains(out, wantLine) {
		t.Fatalf("dry run output missing %q:\n%s", wantLine, out)
	}
	wantOther := tag(s.item(strconv.Itoa(b.ID))) + " backlog   would plan"
	if !strings.Contains(out, wantOther) {
		t.Fatalf("dry run output missing %q:\n%s", wantOther, out)
	}
	if st := s.item(strconv.Itoa(a.ID)).Status; st != "backlog" {
		t.Fatalf("after dry run: status = %q, want backlog", st)
	}
}

func TestMissingPackets(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Plan me")
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,1,'T1','todo')", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,2,'T2','todo')", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,3,'T3','verified')", it.ID)
	s.putDoc("task", "x", it.ID, 1)
	if got := strings.Join(missingPackets(s, it, s.tasks(it)), ","); got != "T2" {
		t.Fatalf("missingPackets = [%s], want [T2]", got)
	}
}

func TestNextActionIsPure(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Pure me")
	s.exec("UPDATE items SET status='building', rerun_from='abc' WHERE id=?", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,1,'T1','verified')", it.ID)
	r := newRunner(s, 2)
	wit, _ := r.reload(it)
	d, _ := r.nextAction(wit)
	if got := s.item(strconv.Itoa(it.ID)).Status; got != "building" {
		t.Fatalf("status after nextAction = %q, want building", got)
	}
	if rf := s.rerunFrom(it.ID); rf != "abc" {
		t.Fatalf("rerun_from after nextAction = %q, want abc", rf)
	}
	if d.reset != "abc" || !d.judging || d.label != "judge" {
		t.Fatalf("decision = %+v, want reset=abc judging label=judge", d)
	}
}

func TestApplyMovesToJudging(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Judge me")
	s.exec("UPDATE items SET status='building', rerun_from='' WHERE id=?", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,status) VALUES(?,1,'T1','verified')", it.ID)
	r := newRunner(s, 2)
	it, _ = r.reload(it)
	nd, _ := r.nextAction(it)
	a, _ := r.apply(it, nd)
	if got := s.item(strconv.Itoa(it.ID)).Status; got != "judging" {
		t.Fatalf("status after apply = %q, want judging", got)
	}
	if a == nil || a.label != "judge" {
		t.Fatalf("apply = %+v, want judge job", a)
	}
}

func TestApplyHoldsStaleItem(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Hold me")
	r := newRunner(s, 2)
	r.staleMode = "hold"
	if a, _ := r.apply(it, decision{hold: "T1 packet stale: x"}); a != nil {
		t.Fatalf("apply hold = %+v, want nil", a)
	}
	if r.held[it.ID] != "T1 packet stale: x" {
		t.Fatalf("held = %q, want %q", r.held[it.ID], "T1 packet stale: x")
	}
	if a, _ := r.apply(it, decision{unhold: true}); a != nil {
		t.Fatalf("apply unhold = %+v, want nil", a)
	}
	if r.held[it.ID] != "" {
		t.Fatalf("held = %q after unhold, want empty", r.held[it.ID])
	}
}
