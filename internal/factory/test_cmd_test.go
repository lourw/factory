package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newTestRepo sets up a store + git repo with test_focused set to cmd, chdir'd in.
func newTestRepo(t *testing.T, cmd string) string {
	t.Helper()
	s := newTestStore(t)
	dir := s.root
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	s.exec("INSERT INTO gate(name,cmd,ord,known_failing) VALUES('test_focused','" + cmd + "',0,0)")
	t.Chdir(dir) // cmdTest opens its own store via findRoot() → cwd
	return dir
}

func TestCmdTestRunPlaceholder(t *testing.T) {
	dir := newTestRepo(t, `echo {} {run} > out`)
	captureStdout(t, func() {
		cmdTest(Args{Pos: []string{"a_test.go"}, Flags: map[string]string{"run": "TestX"}})
	})
	out, err := os.ReadFile(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatalf("reading out: %v", err)
	}
	if string(out) != "a_test.go TestX\n" {
		t.Fatalf("out = %q, want %q", string(out), "a_test.go TestX\n")
	}
}

func TestCmdTestRunDefaultEmpty(t *testing.T) {
	dir := newTestRepo(t, `echo {} {run} > out`)
	captureStdout(t, func() {
		cmdTest(Args{Pos: []string{"a_test.go"}, Flags: map[string]string{}})
	})
	out, err := os.ReadFile(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatalf("reading out: %v", err)
	}
	// echo with an empty quoted arg leaves a trailing space before the newline.
	if string(out) != "a_test.go \n" {
		t.Fatalf("out = %q, want %q", string(out), "a_test.go \n")
	}
}

func TestCmdTestRunWithoutPlaceholderDies(t *testing.T) {
	newTestRepo(t, `echo {} > out`)
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected die, cmdTest returned normally")
		}
		d, ok := r.(dieError)
		if !ok {
			panic(r)
		}
		if !strings.Contains(d.msg, "no {run} placeholder") {
			t.Fatalf("die message = %q, want it to contain %q", d.msg, "no {run} placeholder")
		}
	}()
	captureStdout(t, func() {
		cmdTest(Args{Pos: []string{"a_test.go"}, Flags: map[string]string{"run": "X"}})
	})
}
