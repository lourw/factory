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
