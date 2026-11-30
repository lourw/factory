package factory

import "testing"

func TestRunningJobs(t *testing.T) {
	s := newTestStore(t)
	j2 := s.addRunningJob(2, "T1", "builder")
	s.addRunningJob(1, "plan", "planner")
	jobs := s.runningJobs()
	if len(jobs) != 2 {
		t.Fatalf("want 2 jobs, got %d", len(jobs))
	}
	if jobs[0].ItemID != 1 || jobs[0].Label != "plan" || jobs[0].Agent != "planner" || jobs[0].Started <= 0 {
		t.Fatalf("unexpected first job: %+v", jobs[0])
	}
	s.removeRunningJob(j2)
	if jobs := s.runningJobs(); len(jobs) != 1 || jobs[0].ItemID != 1 {
		t.Fatalf("after remove: %+v", jobs)
	}
	s.addRunningJob(3, "T2", "builder")
	s.clearRunningJobs()
	if jobs := s.runningJobs(); len(jobs) != 0 {
		t.Fatalf("after clear: %+v", jobs)
	}
}
