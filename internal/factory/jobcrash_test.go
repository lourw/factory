package factory

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunJobCrashDoesNotExit(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Crashy")
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	r.runJob(it, "build T1", func() { r.s.item("999") })
	select {
	case id := <-r.done:
		if id != it.ID {
			t.Fatalf("done id = %d, want %d", id, it.ID)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for r.done")
	}
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := tag(it) + " build T1: job crashed: no item '999'"
	if !strings.Contains(string(b), want) {
		t.Errorf("log missing %q:\n%s", want, b)
	}
}

func TestRunJobCrashLimit(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Crashy")
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	for i := 1; i <= 2; i++ {
		r.runJob(it, "build T1", func() { r.s.item("999") })
		select {
		case id := <-r.done:
			if id != it.ID {
				t.Fatalf("done id = %d, want %d", id, it.ID)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for r.done")
		}
		if got := r.crashedOut(it.ID); got != (i >= 2) {
			t.Errorf("crashedOut after %d crash(es) = %v, want %v", i, got, i >= 2)
		}
	}
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := tag(it) + " skipped for the rest of this run after 2 job crashes"
	if !strings.Contains(string(b), want) {
		t.Errorf("log missing %q:\n%s", want, b)
	}
}

func TestHandleDiePrintsAndExits(t *testing.T) {
	setStyledErr(t, false)
	var buf bytes.Buffer
	oldOut, oldExit := dieOut, exitFn
	dieOut = &buf
	code := -1
	exitFn = func(c int) { code = c }
	t.Cleanup(func() { dieOut, exitFn = oldOut, oldExit })
	func() {
		defer handleDie()
		die("boom %d", 1)
	}()
	if got := buf.String(); got != "factory: boom 1\n" {
		t.Errorf("die output = %q, want %q", got, "factory: boom 1\n")
	}
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func TestStopOnDieKillsAgents(t *testing.T) {
	r := newRunner(newTestStore(t), 1)
	cmd := exec.Command("sleep", "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	r.procs[cmd] = true
	r.mu.Unlock()
	func() {
		defer func() {
			p := recover()
			if _, ok := p.(dieError); !ok {
				t.Errorf("recovered %#v, want dieError", p)
			}
		}()
		func() {
			defer r.stopOnDie()
			die("x")
		}()
	}()
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	select {
	case err := <-waited:
		if err == nil {
			t.Error("sleep 30 exited cleanly, want killed by stopOnDie")
		}
	case <-time.After(2 * time.Second):
		cmd.Process.Kill()
		t.Fatal("agent still running 2s after stopOnDie")
	}
}
