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

func TestStoreWritesReturnErrors(t *testing.T) {
	s := newTestStore(t)
	s.db.Close()
	if err := s.setMetaErr("k", "v"); err == nil {
		t.Fatal("setMetaErr on closed db: err = nil, want non-nil")
	}
	if err := s.setCfgErr("backend", "claude"); err == nil {
		t.Fatal("setCfgErr on closed db: err = nil, want non-nil")
	}
	if err := s.setCfgErr("backend", "-"); err == nil {
		t.Fatal("setCfgErr clear on closed db: err = nil, want non-nil")
	}
	if err := s.putDocErr("spec", "body", 1, 0); err == nil {
		t.Fatal("putDocErr on closed db: err = nil, want non-nil")
	}
	if err := s.recordAgentRunErr(1, "build T1", "factory-builder", "opus", 1.5, agentUsage{}, ""); err == nil {
		t.Fatal("recordAgentRunErr on closed db: err = nil, want non-nil")
	}
	if err := s.addAgentSessionErr("ses_x", 1, "build T1"); err == nil {
		t.Fatal("addAgentSessionErr on closed db: err = nil, want non-nil")
	}
	if err := s.removeAgentSessionErr("ses_x"); err == nil {
		t.Fatal("removeAgentSessionErr on closed db: err = nil, want non-nil")
	}
	if err := s.removeRunningJobErr(1); err == nil {
		t.Fatal("removeRunningJobErr on closed db: err = nil, want non-nil")
	}
	if err := s.clearRunningJobsErr(); err == nil {
		t.Fatal("clearRunningJobsErr on closed db: err = nil, want non-nil")
	}
	if err := s.refreshItemStatusErr(1); err == nil {
		t.Fatal("refreshItemStatusErr on closed db: err = nil, want non-nil")
	}
}

func TestOpenStoreErrMissingDB(t *testing.T) {
	st, err := openStoreErr(t.TempDir(), false)
	if err == nil || !strings.Contains(err.Error(), "no factory db in") {
		t.Fatalf("openStoreErr(missing, false) err = %v, want it to contain \"no factory db in\"", err)
	}
	if st != nil {
		t.Fatalf("openStoreErr(missing, false) store = %v, want nil", st)
	}
}

func TestCheckTaskErrClosedDB(t *testing.T) {
	s := newTestStore(t)
	s.db.Close()
	if _, err := s.checkTaskErr(1, 1, false); err == nil {
		t.Fatal("checkTaskErr on closed db: err = nil, want non-nil")
	}
}

func TestItemStateHelpersReturnErrors(t *testing.T) {
	s := newTestStore(t)
	if err := s.refreshItemStatusErr(999); err == nil || err.Error() != "no item '999'" {
		t.Fatalf("refreshItemStatusErr(999) err = %v, want \"no item '999'\"", err)
	}
	if _, err := normTaskListErr("T1,x"); err == nil || !strings.Contains(err.Error(), "bad task ref 'x'") {
		t.Fatalf("normTaskListErr(T1,x) err = %v, want it to contain \"bad task ref 'x'\"", err)
	}
	got, err := normTaskListErr("1, t2")
	if err != nil {
		t.Fatalf("normTaskListErr(1, t2) err = %v, want nil", err)
	}
	if got != "T1,T2" {
		t.Fatalf("normTaskListErr(1, t2) = %q, want \"T1,T2\"", got)
	}
}
