package factory

import (
	"os"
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

func TestGroomCandidate(t *testing.T) {
	s := newTestStore(t)
	a := addItem(s, "Alpha")
	b := addItem(s, "Bravo")
	c := addItem(s, "Charlie")
	s.exec("UPDATE items SET priority=2 WHERE id=?", a.ID)
	s.exec("UPDATE items SET priority=1, park_reason='planner: unclear' WHERE id=?", b.ID)
	s.exec("UPDATE items SET priority=3 WHERE id=?", c.ID)
	r := newRunner(s, 3, 2)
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
	r := newRunner(s, 3, 2)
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

func TestGroomCandidateRespectsFeatureLimit(t *testing.T) {
	s := newTestStore(t)
	f1 := addItem(s, "Feature one")
	f2 := addItem(s, "Feature two")
	b := addItem(s, "Backlog")
	s.exec("UPDATE items SET status='parked' WHERE id=?", f2.ID)
	r := newRunner(s, 3, 2)
	s.exec("UPDATE items SET status='building' WHERE id=?", f1.ID)
	if it, ok := r.groomCandidate(); !ok || it.ID != b.ID {
		t.Fatalf("candidate = %v %v, want backlog item with one feature in flight", it.ID, ok)
	}
	s.exec("UPDATE items SET status='judging' WHERE id=?", f2.ID)
	if _, ok := r.groomCandidate(); ok {
		t.Fatal("want no candidate with --features in flight")
	}
	s.exec("UPDATE items SET status='parked' WHERE id=?", f2.ID)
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
