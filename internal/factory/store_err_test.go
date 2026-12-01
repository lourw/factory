package factory

import (
	"database/sql"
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

func TestRunningJobsRoundTrip(t *testing.T) {
	s := newTestStore(t)
	id, err := s.addRunningJobErr(7, "build T1", "factory-builder")
	if err != nil || id <= 0 {
		t.Fatalf("addRunningJobErr = (%d, %v), want id > 0 and nil error", id, err)
	}
	jobs, err := s.runningJobsErr()
	if err != nil {
		t.Fatalf("runningJobsErr: err = %v, want nil", err)
	}
	if len(jobs) != 1 || jobs[0].ItemID != 7 || jobs[0].Label != "build T1" || jobs[0].Agent != "factory-builder" {
		t.Fatalf("runningJobsErr = %+v, want one job {7 build T1 factory-builder}", jobs)
	}
	if err := s.removeRunningJobErr(id); err != nil {
		t.Fatalf("removeRunningJobErr(%d): err = %v, want nil", id, err)
	}
	if jobs, err = s.runningJobsErr(); err != nil || len(jobs) != 0 {
		t.Fatalf("runningJobsErr after remove = (%+v, %v), want empty, nil", jobs, err)
	}
	if _, err := s.addRunningJobErr(8, "judge T1", "factory-judge"); err != nil {
		t.Fatalf("addRunningJobErr (re-add): err = %v, want nil", err)
	}
	if err := s.clearRunningJobsErr(); err != nil {
		t.Fatalf("clearRunningJobsErr: err = %v, want nil", err)
	}
	if jobs, err = s.runningJobsErr(); err != nil || len(jobs) != 0 {
		t.Fatalf("runningJobsErr after clear = (%+v, %v), want empty, nil", jobs, err)
	}
	s.db.Close()
	if err := s.recordAgentRunErr(1, "build T1", "factory-builder", "opus", 1.5, agentUsage{}, ""); err == nil {
		t.Fatal("recordAgentRunErr on closed db: err = nil, want non-nil")
	}
	if err := s.addAgentSessionErr("ses_x", 1, "build T1"); err == nil {
		t.Fatal("addAgentSessionErr on closed db: err = nil, want non-nil")
	}
	if err := s.removeAgentSessionErr("ses_x"); err == nil {
		t.Fatal("removeAgentSessionErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.agentSessionsErr(); err == nil {
		t.Fatal("agentSessionsErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.addRunningJobErr(1, "build T1", "factory-builder"); err == nil {
		t.Fatal("addRunningJobErr on closed db: err = nil, want non-nil")
	}
	if _, err := s.runningJobsErr(); err == nil {
		t.Fatal("runningJobsErr on closed db: err = nil, want non-nil")
	}
	if err := s.clearRunningJobsErr(); err == nil {
		t.Fatal("clearRunningJobsErr on closed db: err = nil, want non-nil")
	}
}

func TestGateStoreErrors(t *testing.T) {
	s := newTestStore(t)
	if pass, err := s.GateCachePass("test", "key"); err != nil || pass {
		t.Fatalf("GateCachePass with no rows = (%v, %v), want (false, nil)", pass, err)
	}
	if _, err := s.GateCmd("setup"); err != sql.ErrNoRows {
		t.Fatalf("GateCmd with no row err = %v, want sql.ErrNoRows", err)
	}
	if ok, ts, err := s.LastGateRun("test"); err != nil || ok || ts != 0 {
		t.Fatalf("LastGateRun with no rows = (%v, %v, %v), want (false, 0, nil)", ok, ts, err)
	}
	if err := s.RecordGateRun(1, 1, "test", true, 0.5, "log", ""); err != nil {
		t.Fatalf("RecordGateRun: err = %v, want nil", err)
	}
	if pass, err := s.GateCachePass("test", ""); err != nil || pass {
		t.Fatalf("GateCachePass with empty key = (%v, %v), want (false, nil)", pass, err)
	}
	if ok, ts, err := s.LastGateRun("test"); err != nil || !ok || ts <= 0 {
		t.Fatalf("LastGateRun after record = (%v, %v, %v), want (true, ts > 0, nil)", ok, ts, err)
	}
	s.db.Close()
	if err := s.RecordGateRun(1, 1, "test", true, 0.5, "log", ""); err == nil {
		t.Fatal("RecordGateRun on closed db: err = nil, want non-nil")
	}
	if _, err := s.GateCachePass("test", "key"); err == nil {
		t.Fatal("GateCachePass on closed db: err = nil, want non-nil")
	}
	if _, err := s.GateCmd("setup"); err == nil {
		t.Fatal("GateCmd on closed db: err = nil, want non-nil")
	}
	if _, err := s.GateEnv(); err == nil {
		t.Fatal("GateEnv on closed db: err = nil, want non-nil")
	}
	if _, _, err := s.LastGateRun("test"); err == nil {
		t.Fatal("LastGateRun on closed db: err = nil, want non-nil")
	}
}

func TestStatsReadMethodsClosedDB(t *testing.T) {
	s := newTestStore(t)
	s.db.Close()
	if _, err := s.Store.MergedAt(1); err == nil {
		t.Fatal("MergedAt on closed db: err = nil, want non-nil")
	}
	if _, _, _, err := s.Store.TaskTotals(); err == nil {
		t.Fatal("TaskTotals on closed db: err = nil, want non-nil")
	}
	if _, err := s.Store.RecentGateStats(200); err == nil {
		t.Fatal("RecentGateStats on closed db: err = nil, want non-nil")
	}
	if _, err := s.Store.AgentRunStats(); err == nil {
		t.Fatal("AgentRunStats on closed db: err = nil, want non-nil")
	}
	if _, err := s.Store.AgentRunTools(); err == nil {
		t.Fatal("AgentRunTools on closed db: err = nil, want non-nil")
	}
	if _, err := s.Store.MergedItemCosts(); err == nil {
		t.Fatal("MergedItemCosts on closed db: err = nil, want non-nil")
	}
	if _, _, _, _, _, _, err := s.Store.RunTotals(1); err == nil {
		t.Fatal("RunTotals on closed db: err = nil, want non-nil")
	}
}

func TestItemRowMethods(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Row methods")
	s.exec("INSERT INTO tasks(item_id,n,title,covers) VALUES(?,1,'a','AC1')", it.ID)
	if got, err := s.MaxTaskN(it.ID); err != nil || got != 1 {
		t.Fatalf("MaxTaskN = (%d, %v), want (1, nil)", got, err)
	}
	tk, err := s.TaskAt(it.ID, 1)
	if err != nil || tk.Title != "a" {
		t.Fatalf("TaskAt = (%+v, %v), want title \"a\", nil", tk, err)
	}
	if got, err := s.ItemStatus(it.ID); err != nil || got != it.Status {
		t.Fatalf("ItemStatus = (%q, %v), want (%q, nil)", got, err, it.Status)
	}
	if err := s.putDocErr("spec", "body", it.ID, 0); err != nil {
		t.Fatalf("putDocErr: err = %v, want nil", err)
	}
	docs, err := s.DocList(it.ID)
	if err != nil || len(docs) != 1 || docs[0].Kind != "spec" || docs[0].N != 0 {
		t.Fatalf("DocList = (%+v, %v), want [{spec 0}], nil", docs, err)
	}
	if err := s.eventErr(it.ID, "note", "first", 0); err != nil {
		t.Fatalf("eventErr(first): err = %v, want nil", err)
	}
	if err := s.eventErr(it.ID, "note", "second", 0); err != nil {
		t.Fatalf("eventErr(second): err = %v, want nil", err)
	}
	evs, err := s.RecentEvents(it.ID, 10)
	if err != nil || len(evs) != 2 || evs[0].Msg != "second" || evs[1].Msg != "first" {
		t.Fatalf("RecentEvents = (%+v, %v), want [second first], nil", evs, err)
	}
	s.db.Close()
	if _, err := s.MaxTaskN(it.ID); err == nil {
		t.Fatal("MaxTaskN on closed db: err = nil, want non-nil")
	}
	if _, err := s.TaskAt(it.ID, 1); err == nil {
		t.Fatal("TaskAt on closed db: err = nil, want non-nil")
	}
	if _, err := s.ItemStatus(it.ID); err == nil {
		t.Fatal("ItemStatus on closed db: err = nil, want non-nil")
	}
	if _, err := s.DocList(it.ID); err == nil {
		t.Fatal("DocList on closed db: err = nil, want non-nil")
	}
	if _, err := s.RecentEvents(it.ID, 10); err == nil {
		t.Fatal("RecentEvents on closed db: err = nil, want non-nil")
	}
}

func TestRunTotalsAggregates(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Run totals")
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd) VALUES(1000,?,'build','b',60,1.25)", it.ID)
	s.exec("INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd) VALUES(1600,?,'judge','j',30,0.50)", it.ID)
	runs, cost, secs, _, _, started, err := s.Store.RunTotals(it.ID)
	if err != nil {
		t.Fatalf("RunTotals: err = %v, want nil", err)
	}
	if runs != 2 || cost != 1.75 || secs != 90 || started != 940 {
		t.Fatalf("RunTotals = (%d, %v, %v, %v), want (2, 1.75, 90, 940)", runs, cost, secs, started)
	}
}
