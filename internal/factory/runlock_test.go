package factory

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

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
