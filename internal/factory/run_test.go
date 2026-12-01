package factory

import (
	"os"
	"strings"
	"testing"
)

func TestAgentDiedRetriesThenGivesUp(t *testing.T) {
	s := newTestStore(t)
	r := newRunner(s, 1)
	it := Item{ID: 1, Slug: "x"}
	if !r.agentDied(it, "build T1") || !r.agentDied(it, "build T1") {
		t.Fatal("want retry on the 1st and 2nd death")
	}
	if r.agentDied(it, "build T1") {
		t.Fatal("want give-up on the 3rd consecutive death")
	}
	if !r.agentDied(it, "build T1") {
		t.Fatal("want counter reset after giving up")
	}
	r.agentAnswered(it, "build T1")
	if !r.agentDied(it, "build T1") {
		t.Fatal("want counter reset after agentAnswered")
	}
	if !r.agentDied(it, "build T2") {
		t.Fatal("a different label should have its own count")
	}
	// The verifier and judge labels count independently of "build T1".
	for i := 1; i <= 2; i++ {
		if !r.agentDied(it, "verify T1") || !r.agentDied(it, "judge") {
			t.Fatalf("want retry on death %d for verify T1 and judge", i)
		}
	}
	if r.agentDied(it, "verify T1") || r.agentDied(it, "judge") {
		t.Fatal("want give-up on the 3rd consecutive death for verify T1 and judge")
	}
}

func TestNextActionRescopesBlocked(t *testing.T) {
	s := newTestStore(t)
	r := newRunner(s, 1)
	it := addItem(s, "Stuck feature")
	s.setStatus(it, "building", "")
	s.exec("INSERT INTO tasks(item_id,n,title,status,note) VALUES(?,1,'a','blocked','builder blocked: no')", it.ID)

	it = s.item("1")
	if a := r.nextAction(it, true); a == nil || a.label != "rescope" {
		t.Fatalf("blocked task, rescopes=0: want rescope, got %+v", a)
	}

	s.exec("UPDATE items SET rescopes=2 WHERE id=?", it.ID)
	it = s.item("1")
	if a := r.nextAction(it, true); a == nil || !strings.HasPrefix(a.label, "needs you") {
		t.Fatalf("after 2 rescopes: want needs you, got %+v", a)
	}

	s.exec("UPDATE items SET rescopes=0 WHERE id=?", it.ID)
	s.exec("UPDATE tasks SET status='failed', fixes=2 WHERE item_id=? AND n=1", it.ID)
	it = s.item("1")
	if a := r.nextAction(it, true); a == nil || a.label != "rescope" {
		t.Fatalf("failed with fixes=2 (dry): want rescope, got %+v", a)
	}
}

func TestNoParkInRunner(t *testing.T) {
	for _, name := range []string{"scheduler.go", "integration.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.Contains(string(b), ".park(") {
			t.Fatalf("%s still calls .park(", name)
		}
	}
}
