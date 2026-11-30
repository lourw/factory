package factory

import (
	"strconv"
	"testing"
)

// TestNextActionDry pins down the labels nextAction reports in dry mode for each state of an
// in-flight feature: plan, build, verify, fix, rescope, judge, merge and the needs-you cases
// that replaced the old park labels. Dry mode only labels, it never writes, so the last block
// asserts the rescope case left the DB untouched.
func TestNextActionDry(t *testing.T) {
	type taskSpec struct {
		status string
		fixes  int
		packet bool
	}
	cases := []struct {
		name   string
		status string
		tasks  []taskSpec
		want   string
	}{
		{name: "plan", status: "building",
			tasks: []taskSpec{{status: "todo"}},
			want:  "plan T1"},
		{name: "build", status: "building",
			tasks: []taskSpec{{status: "todo", packet: true}},
			want:  "build T1"},
		{name: "verify", status: "building",
			tasks: []taskSpec{{status: "built", packet: true}},
			want:  "verify T1"},
		{name: "fix", status: "building",
			tasks: []taskSpec{{status: "failed", packet: true}},
			want:  "fix T1"},
		// fixes exhausted: the task counts as blocked and the item has rescopes left.
		{name: "rescope", status: "building",
			tasks: []taskSpec{{status: "failed", fixes: 2, packet: true}},
			want:  "rescope"},
		{name: "judge from building", status: "building",
			tasks: []taskSpec{{status: "verified", packet: true}, {status: "verified", packet: true}},
			want:  "judge"},
		{name: "judging", status: "judging",
			tasks: []taskSpec{{status: "verified", packet: true}},
			want:  "judge"},
		{name: "merging", status: "merging",
			tasks: []taskSpec{{status: "verified", packet: true}},
			want:  "merge"},
		// needs-you cases, one row each so they are easy to update.
		{name: "needs you: no tasks", status: "building",
			want: "needs you: no tasks"},
	}

	var rescopeStore *Store
	var rescopeItem Item

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newTestStore(t)
			it := addItem(s, c.name)
			s.exec("UPDATE items SET status=? WHERE id=?", c.status, it.ID)
			for i, ts := range c.tasks {
				n := i + 1
				s.exec("INSERT INTO tasks(item_id,n,title,status,fixes) VALUES(?,?,?,?,?)", it.ID, n, "t", ts.status, ts.fixes)
				if ts.packet {
					s.putDoc("task", "## Goal\nx\n", it.ID, n)
				}
			}
			r := newRunner(s, 2)
			id := strconv.Itoa(it.ID)
			a := r.nextAction(s.item(id), true)
			label := "-"
			if a != nil {
				label = a.label
			}
			if label != c.want {
				t.Fatalf("want %q, got %q", c.want, label)
			}
			if c.name == "rescope" {
				rescopeStore, rescopeItem = s, it
			}
		})
	}

	if rescopeStore == nil {
		t.Fatal("rescope case did not run")
	}
	if st := rescopeStore.item(strconv.Itoa(rescopeItem.ID)).Status; st != "building" {
		t.Fatalf("dry run changed item status: %s", st)
	}
	tasks := rescopeStore.tasks(rescopeStore.item(strconv.Itoa(rescopeItem.ID)))
	if len(tasks) != 1 || tasks[0].Status != "failed" {
		t.Fatalf("dry run changed the failed task: %+v", tasks)
	}
}
