package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

func TestAcquireRunLockErrActive(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	if err := os.WriteFile(lockPath(root), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		t.Fatal(err)
	}
	err := acquireRunLockErr(root, "x")
	if err == nil {
		t.Fatal("acquireRunLockErr = nil; want busy error")
	}
	want := fmt.Sprintf("a factory run is already active (pid %d)", cmd.Process.Pid)
	if err.Error() != want {
		t.Fatalf("acquireRunLockErr = %q; want %q", err.Error(), want)
	}
}

func TestStopRunSignalsLockedPid(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	if err := os.WriteFile(lockPath(root), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		t.Fatal(err)
	}
	pid, err := stopRun(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if pid != cmd.Process.Pid {
		t.Fatalf("pid = %d, want %d", pid, cmd.Process.Pid)
	}
	_ = cmd.Wait()
	ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
		t.Fatalf("process state = %v, want terminated by SIGTERM", cmd.ProcessState)
	}
}

func TestStopRunNoActiveRun(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err != nil {
		t.Fatal(err)
	}
	pid, err := stopRun(root, false)
	if pid != 0 || err != nil {
		t.Fatalf("stopRun = %d, %v; want 0, nil", pid, err)
	}
}

func TestRunLockRecordsLogPath(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err != nil {
		t.Fatal(err)
	}
	acquireRunLock(root, "/x/run-1.log")
	pid, logPath := activeRunLog(root)
	if pid != os.Getpid() || logPath != "/x/run-1.log" {
		t.Fatalf("activeRunLog = %d, %q; want %d, %q", pid, logPath, os.Getpid(), "/x/run-1.log")
	}

	if err := os.WriteFile(lockPath(root), []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := activeRun(root); got != os.Getpid() {
		t.Fatalf("activeRun = %d; want %d", got, os.Getpid())
	}
	if _, logPath := activeRunLog(root); logPath != "" {
		t.Fatalf("activeRunLog path = %q; want empty", logPath)
	}
}
