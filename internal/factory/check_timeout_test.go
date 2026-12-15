package factory

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A hung command is killed along with the processes it started, and the
// failure excerpt says so and names the last output.
func TestRunCheckTimeoutKillsTree(t *testing.T) {
	dir := t.TempDir()
	// The grandchild ignores SIGTERM and is not bash's direct child.
	cmd := `echo "test hangs ..."; (bash -c 'trap "" TERM; echo $$ > pid; while :; do sleep 0.1; done'; true); true`
	start := time.Now()
	ok, _, log := runCheck(dir, "test", cmd, dir, nil, time.Second)
	if ok {
		t.Fatal("a timed-out check passed")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("runCheck took %s", d)
	}
	ex := excerpt(log)
	for _, want := range []string{"timed out after 1s", "last output: test hangs ..."} {
		if !strings.Contains(ex, want) {
			t.Errorf("excerpt missing %q:\n%s", want, ex)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; syscall.Kill(pid, 0) == nil; i++ {
		if i == 50 {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("grandchild %d outlived the timeout", pid)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestRunCheckWithinLimit(t *testing.T) {
	dir := t.TempDir()
	for _, limit := range []time.Duration{0, time.Minute} {
		if ok, _, _ := runCheck(dir, "pass", "true", dir, nil, limit); !ok {
			t.Errorf("limit %s: passing command failed", limit)
		}
		if ok, _, _ := runCheck(dir, "fail", "exit 3", dir, nil, limit); ok {
			t.Errorf("limit %s: failing command passed", limit)
		}
	}
}

// The setting reaches the gate: a hung check fails it.
func TestGateCheckTimeout(t *testing.T) {
	dir := newTestRepo(t, "true")
	s := cur()
	s.exec("INSERT INTO gate(name,cmd,ord,known_failing) VALUES('test','sleep 30',1,0)")
	if err := s.setCfgErr("check_timeout", "500ms"); err != nil {
		t.Fatal(err)
	}
	ok, out, err := runGate(s, dir, 0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ok || !strings.Contains(out, "timed out after 500ms") || !strings.Contains(out, "GATE: FAIL (test)") {
		t.Fatalf("ok=%v, summary:\n%s", ok, out)
	}
}

func TestCheckTimeoutSetting(t *testing.T) {
	s := newTestStore(t)
	for _, c := range []struct {
		val  string
		want time.Duration
		bad  bool
	}{{"", defaultCheckTimeout, false}, {"30m", 30 * time.Minute, false}, {"off", 0, false}, {"15", 0, true}, {"-1m", 0, true}} {
		if err := s.setCfgErr("check_timeout", c.val); err != nil {
			t.Fatal(err)
		}
		got, err := s.checkTimeout()
		if got != c.want || (err != nil) != c.bad {
			t.Errorf("check_timeout %q = %s, %v", c.val, got, err)
		}
	}
}
