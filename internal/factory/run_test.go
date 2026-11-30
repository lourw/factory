package factory

import "testing"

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
