package factory

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFollowLogStreamsUntilDead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.log")
	if err := os.WriteFile(path, []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var alive atomic.Bool
	alive.Store(true)
	var buf bytes.Buffer
	var ferr error
	done := make(chan struct{})
	go func() {
		ferr = followLog(path, &buf, alive.Load, 10*time.Millisecond)
		close(done)
	}()

	time.Sleep(30 * time.Millisecond)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("b\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	time.Sleep(30 * time.Millisecond)
	alive.Store(false)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("followLog did not return after run died")
	}
	if ferr != nil {
		t.Fatalf("followLog error: %v", ferr)
	}
	if got := buf.String(); got != "a\nb\n" {
		t.Fatalf("got %q, want %q", got, "a\nb\n")
	}
}

func TestFollowLogMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.log")
	var buf bytes.Buffer
	if err := followLog(path, &buf, func() bool { return false }, time.Millisecond); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLatestRunLog(t *testing.T) {
	root := t.TempDir()
	if got := latestRunLog(root); got != "" {
		t.Fatalf("no logs: got %q, want \"\"", got)
	}
	dir := filepath.Join(root, ".factory", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"run-20260102-000000.log", "run-20260101-000000.log"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := filepath.Join(dir, "run-20260102-000000.log")
	if got := latestRunLog(root); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAttachIdle(t *testing.T) {
	root := t.TempDir()
	var buf bytes.Buffer
	attachIdle(root, &buf)
	if got := buf.String(); got != "no factory run active\n" {
		t.Fatalf("empty root: got %q", got)
	}

	dir := filepath.Join(root, ".factory", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var content, tail strings.Builder
	for i := 1; i <= 50; i++ {
		fmt.Fprintf(&content, "l%d\n", i)
		if i >= 11 {
			fmt.Fprintf(&tail, "l%d\n", i)
		}
	}
	p := filepath.Join(dir, "run-20260101-000000.log")
	if err := os.WriteFile(p, []byte(content.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	attachIdle(root, &buf)
	want := "no factory run active; last log: " + p + "\n" + tail.String()
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
