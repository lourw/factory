package factory

import (
	"strconv"
	"strings"
	"testing"
)

func TestStoreLookupsReturnErrors(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Err forms")

	if _, err := s.itemErr("999"); err == nil || err.Error() != "no item '999'" {
		t.Fatalf("itemErr(999) err = %v, want \"no item '999'\"", err)
	}
	if _, err := taskNErr("x"); err == nil || !strings.Contains(err.Error(), "bad task ref 'x'") {
		t.Fatalf("taskNErr(x) err = %v, want it to contain \"bad task ref 'x'\"", err)
	}
	if _, err := s.taskErr(it, "T9"); err == nil || err.Error() != "no task T9 in 001" {
		t.Fatalf("taskErr(T9) err = %v, want \"no task T9 in 001\"", err)
	}
	if err := s.setStatusErr(it, "bogus", ""); err == nil || !strings.HasPrefix(err.Error(), "bad status 'bogus'") {
		t.Fatalf("setStatusErr(bogus) err = %v, want prefix \"bad status 'bogus'\"", err)
	}
	if got := s.item(strconv.Itoa(it.ID)).Status; got != it.Status {
		t.Fatalf("status after bad setStatusErr = %q, want unchanged %q", got, it.Status)
	}
}

func TestStoreListsReturnErrors(t *testing.T) {
	s := newTestStore(t)
	s.db.Close()
	if _, err := s.itemsWithStatusErr(inFlight); err == nil {
		t.Fatal("itemsWithStatusErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.tasksErr(Item{ID: 1}); err == nil {
		t.Fatal("tasksErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.agentSessionsErr(); err == nil {
		t.Fatal("agentSessionsErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.runningJobsErr(); err == nil {
		t.Fatal("runningJobsErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.mergedSinceErr(0); err == nil {
		t.Fatal("mergedSinceErr on closed db: err = nil, want non-nil")
	}
}
