package factory

import (
	"strings"
	"testing"
)

// oldBuildBriefLen is len(briefBuild) for the fixture below, minus the
// temp-dir-dependent worktree line, measured on main before the trim.
const oldBuildBriefLen = 1446

func TestBriefTrim(t *testing.T) {
	t.Setenv("FACTORY_BACKEND", "opencode")
	s := newTestStore(t)
	it := addItem(s, "Trim")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: one", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers) VALUES(?,1,'a','AC1')", it.ID)
	s.putDoc("task", "## Goal\nDo a thing.", it.ID, 1)
	got := briefBuild(s, it, s.task(it, "T1"), false)
	n := len(got) - len(worktreeLine(s, it))
	t.Logf("normalized len: %d", n)
	for _, bad := range []string{"(none)", "Don't commit", "Never run raw"} {
		if strings.Contains(got, bad) {
			t.Errorf("brief contains %q", bad)
		}
	}
	if float64(n) > 0.85*float64(oldBuildBriefLen) {
		t.Errorf("brief %d bytes, want ≤85%% of %d", n, oldBuildBriefLen)
	}
	if lines := strings.Split(strings.TrimSpace(tpl("report")), "\n"); len(lines) > 12 {
		t.Errorf("report template has %d lines, want ≤12", len(lines))
	}
	for _, w := range []string{"Status", "Gate", "Changed", "Tests", "Follow-ups", "Blocker"} {
		if !strings.Contains(tpl("report"), w) {
			t.Errorf("report template missing %q", w)
		}
	}
	if section("X", "") != "## X\n(none)" {
		t.Error("section() behavior changed")
	}
}

func TestEarlierTasks(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Handover")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: one", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status,sha) VALUES(?,1,'first','AC1','verified','abcdef0123456789')", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,deps) VALUES(?,2,'second','AC1','T1')", it.ID)
	s.putDoc("task", "## Goal\nDo one.", it.ID, 1)
	s.putDoc("task", "## Goal\nDo two.", it.ID, 2)
	s.putDoc("report", "Status: done\nGate: PASS\n## Changed\n- `a.go`: added Foo\n- `b.go`: x\n- `c.go`: y\n\n## Tests\n- `TestFoo`: z\n"+
		"## Follow-ups\n- `path`: what\n- f1\n- f2\n- f3", it.ID, 1)
	t.Setenv("FACTORY_BACKEND", "claude")
	got := briefBuild(s, it, s.task(it, "T2"), false)
	for _, w := range []string{"## Earlier tasks", "T1 first (abcdef01)", "  - `a.go`: added Foo", "  - f3"} {
		if !strings.Contains(got, w) {
			t.Errorf("claude brief missing %q:\n%s", w, got)
		}
	}
	sec, _, _ := strings.Cut(got[strings.Index(got, "## Earlier tasks"):], "## Packet")
	if strings.Contains(sec, "TestFoo") || strings.Contains(sec, "`path`: what") || strings.Contains(got, "Dependencies") {
		t.Errorf("brief has Tests/placeholder/Dependencies lines:\n%s", got)
	}
	t.Setenv("FACTORY_BACKEND", "opencode")
	got = briefBuild(s, it, s.task(it, "T2"), false)
	if !strings.Contains(got, "added Foo") || strings.Contains(got, "f2") {
		t.Errorf("opencode cap wrong:\n%s", got)
	}
	if b := briefBuild(s, it, s.task(it, "T1"), false); strings.Contains(b, "Earlier tasks") {
		t.Error("T1 brief has Earlier tasks")
	}
	s.exec("UPDATE tasks SET status='todo' WHERE item_id=? AND n=1", it.ID)
	if got = briefBuild(s, it, s.task(it, "T2"), false); !strings.Contains(got, "T1: todo") {
		t.Errorf("unfinished dep not listed:\n%s", got)
	}
}

func TestBriefGroom(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Thing")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", it.ID, 0)
	got := briefGroom(s, it)
	for _, w := range []string{"Backlog planning brief", "**AC1**: x", "DECISION: ready | needs-human", "factory set 1 --requires", "requires: 1"} {
		if !strings.Contains(got, w) {
			t.Errorf("groom brief missing %q:\n%s", w, got)
		}
	}
}

func TestBriefJudgeLessons(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Thing")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'t','AC1','verified')", it.ID)
	s.putDoc("lessons", "- use t.TempDir", 0, 0)
	if got := briefJudge(s, it); strings.Contains(got, "write lessons --append") {
		t.Errorf("no-friction brief should have no lessons instruction:\n%s", got)
	}
	s.exec("UPDATE tasks SET fixes=1 WHERE item_id=? AND n=1", it.ID)
	got := briefJudge(s, it)
	for _, w := range []string{"write lessons --append", "use t.TempDir"} {
		if !strings.Contains(got, w) {
			t.Errorf("fix-round brief missing %q:\n%s", w, got)
		}
	}
	s.exec("UPDATE tasks SET fixes=0 WHERE item_id=? AND n=1", it.ID)
	s.putDoc("verify", "- [blocking] boom", it.ID, 1)
	if got = briefJudge(s, it); !strings.Contains(got, "write lessons --append") {
		t.Errorf("blocking-finding brief missing lessons instruction:\n%s", got)
	}
}

func TestBriefGroomDecides(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Thing")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", it.ID, 0)
	got := briefGroom(s, it)
	for _, w := range []string{"DECIDED:", "least surprising", "costly to reverse", "DECISION: ready | needs-human"} {
		if !strings.Contains(got, w) {
			t.Errorf("groom brief missing %q:\n%s", w, got)
		}
	}
}

func TestBriefsOfferNeedsHuman(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "NeedsHuman")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers) VALUES(?,1,'a','AC1')", it.ID)
	for name, got := range map[string]string{"plan": briefPlan(s, it), "judge": briefJudge(s, it)} {
		if !strings.Contains(got, "needs-human") {
			t.Errorf("%s brief missing needs-human:\n%s", name, got)
		}
		if strings.Contains(got, "| park") {
			t.Errorf("%s brief still offers park:\n%s", name, got)
		}
	}
}

func TestBriefRescope(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Thing")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'a','AC1','verified')", it.ID)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status,fixes,note) VALUES(?,2,'b','AC1','blocked',2,'stuck')", it.ID)
	s.putDoc("task", "## Goal\nDo b.", it.ID, 2)
	s.putDoc("verify", "- [blocking] boom", it.ID, 2)
	got := briefRescope(s, it)
	for _, w := range []string{"Rescope brief", "**AC1**: x", "fix rounds: 2", "boom", "--status dropped", "DECISION: rescoped | needs-human"} {
		if !strings.Contains(got, w) {
			t.Errorf("rescope brief missing %q:\n%s", w, got)
		}
	}
}

func TestVerifyBriefDropsReadFirst(t *testing.T) {
	t.Setenv("FACTORY_BACKEND", "opencode")
	s := newTestStore(t)
	it := addItem(s, "Trim")
	s.putDoc("spec", "## Acceptance criteria\n- **AC1**: one", it.ID, 0)
	s.exec("INSERT INTO tasks(item_id,n,title,covers,sha) VALUES(?,1,'a','AC1',?)", it.ID, strings.Repeat("a", 40))
	s.putDoc("task", "## Goal\nDo a thing.\n## Read first (only these)\n- `x.go:1-5`: x\n## Do\n- step", it.ID, 1)
	verify := briefVerify(s, it, s.task(it, "T1"), false)
	for _, want := range []string{"## Goal", "## Do", "- step"} {
		if !strings.Contains(verify, want) {
			t.Errorf("verify brief missing %q", want)
		}
	}
	for _, bad := range []string{"## Read first", "x.go:1-5"} {
		if strings.Contains(verify, bad) {
			t.Errorf("verify brief contains %q", bad)
		}
	}
	build := briefBuild(s, it, s.task(it, "T1"), false)
	if !strings.Contains(build, "## Read first") {
		t.Error("build brief lost the Read first section")
	}
	// Packet ending with Read first (no next heading): section removed, rest kept.
	s.putDoc("task", "## Goal\nDo a thing.\n## Read first (only these)\n- `x.go:1-5`: x", it.ID, 1)
	verify = briefVerify(s, it, s.task(it, "T1"), false)
	for _, bad := range []string{"## Read first", "x.go:1-5"} {
		if strings.Contains(verify, bad) {
			t.Errorf("verify brief kept a trailing Read first section: %q", bad)
		}
	}
	for _, want := range []string{"## Goal", "Do a thing."} {
		if !strings.Contains(verify, want) {
			t.Errorf("verify brief missing %q", want)
		}
	}
}

func TestVerificationBlockRunHint(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Run hint")
	s.exec("INSERT INTO gate(name,cmd) VALUES('test_focused','go test ./$(dirname {}) -run {run}')")
	block := verificationBlock(s, it, 1)
	if !strings.Contains(block, "--run <test name>") {
		t.Errorf("verification block missing --run hint with {run} placeholder:\n%s", block)
	}
	s.exec("DELETE FROM gate")
	s.exec("INSERT INTO gate(name,cmd) VALUES('test_focused','go test ./$(dirname {})')")
	block = verificationBlock(s, it, 1)
	if strings.Contains(block, "--run") {
		t.Errorf("verification block advertises --run without a {run} placeholder:\n%s", block)
	}
}
