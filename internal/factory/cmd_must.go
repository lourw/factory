package factory

// Exiting forms of library helpers. Only commands (cmd_*.go, main.go) may call these; library code calls the Err forms and returns or logs the error.

import (
	"database/sql"
	"fmt"
)

// dieError is what die panics with; Main and run jobs recover it.
type dieError struct{ msg string }

func die(format string, a ...any) {
	panic(dieError{fmt.Sprintf(format, a...)})
}

func check(err error) {
	if err != nil {
		die("%v", err)
	}
}

func git(dir string, args ...string) string {
	out, err := gitOut(dir, args...)
	check(err)
	return out
}

func (s *Store) exec(q string, args ...any) sql.Result {
	r, err := s.execErr(q, args...)
	check(err)
	return r
}

func (s *Store) item(ref string) Item {
	it, err := s.itemErr(ref)
	check(err)
	return it
}

func (s *Store) event(itemID int, kind, msg string, n int) {
	check(s.eventErr(itemID, kind, msg, n))
}

func (s *Store) setStatus(it Item, status, why string) {
	check(s.setStatusErr(it, status, why))
}

func taskN(ref string) int {
	n, err := taskNErr(ref)
	check(err)
	return n
}

func (s *Store) task(it Item, ref string) Task {
	t, err := s.taskErr(it, ref)
	check(err)
	return t
}

func (s *Store) items(where string, args ...any) []Item {
	out, err := s.itemsErr(where, args...)
	check(err)
	return out
}

func (s *Store) itemsWithStatus(sts []string) []Item {
	out, err := s.itemsWithStatusErr(sts)
	check(err)
	return out
}

func (s *Store) tasks(it Item) []Task {
	ts, err := s.tasksErr(it)
	check(err)
	return ts
}

func (s *Store) agentSessions() []string {
	ids, err := s.agentSessionsErr()
	check(err)
	return ids
}

func (s *Store) addRunningJob(itemID int, label, agent string) int64 {
	id, err := s.addRunningJobErr(itemID, label, agent)
	check(err)
	return id
}

func (s *Store) runningJobs() []runningJob {
	jobs, err := s.runningJobsErr()
	check(err)
	return jobs
}

func (s *Store) mergedSince(ts float64) []Item {
	out, err := s.mergedSinceErr(ts)
	check(err)
	return out
}

func (s *Store) setMeta(key, val string) {
	check(s.setMetaErr(key, val))
}

func (s *Store) setCfg(key, val string) {
	check(s.setCfgErr(key, val))
}

func (s *Store) putDoc(kind, body string, itemID, n int) {
	check(s.putDocErr(kind, body, itemID, n))
}

func (s *Store) recordAgentRun(itemID int, label, agent, model string, secs float64, u agentUsage, tools string) {
	check(s.recordAgentRunErr(itemID, label, agent, model, secs, u, tools))
}

func (s *Store) addAgentSession(id string, itemID int, label string) {
	check(s.addAgentSessionErr(id, itemID, label))
}

func (s *Store) removeAgentSession(id string) {
	check(s.removeAgentSessionErr(id))
}

func (s *Store) removeRunningJob(id int64) {
	check(s.removeRunningJobErr(id))
}

func (s *Store) clearRunningJobs() {
	check(s.clearRunningJobsErr())
}

func (s *Store) refreshItemStatus(itemID int) {
	check(s.refreshItemStatusErr(itemID))
}

func (s *Store) markRerun(it Item, n int, why string) []int {
	ts, err := s.tasksErr(it)
	check(err)
	affected, from := rerunPlan(s, it, n, ts)
	check(s.resetTasksErr(it, n, affected, from, why))
	return affected
}

func normTaskList(s string) string {
	out, err := normTaskListErr(s)
	check(err)
	return out
}

func (s *Store) needsYou(it Item, reason string) {
	check(s.needsYouErr(it, reason))
}

func openStore(root string, create bool) *Store {
	st, err := openStoreErr(root, create)
	check(err)
	return st
}

func cur() *Store { return openStore(findRoot(), false) }

func writeRegistry(paths []string) {
	check(writeRegistryErr(paths))
}

func register(root string) {
	check(registerErr(root))
}

func mainBranch(s *Store) string {
	b, err := mainBranchErr(s)
	check(err)
	return b
}

func ensureIntegration(s *Store) string {
	wt, err := ensureIntegrationErr(s)
	check(err)
	return wt
}

func acquireRunLock(root, logPath string) {
	check(acquireRunLockErr(root, logPath))
}

func refBase(s *Store) string {
	b, err := refBaseErr(s)
	check(err)
	return b
}

func (s *Store) storeRefs(itemID, n int, body string) {
	check(s.storeRefsErr(itemID, n, body))
}

func (s *Store) refs(itemID, n int) []packetRef {
	refs, err := s.refsErr(itemID, n)
	check(err)
	return refs
}

func (s *Store) checkTask(itemID, n int, fix bool) []refResult {
	rs, err := s.checkTaskErr(itemID, n, fix)
	check(err)
	return rs
}

func (s *Store) envFor(c execCtx) []string {
	env, err := s.envForErr(c)
	check(err)
	return env
}
