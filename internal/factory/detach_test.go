package factory

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func TestShouldDetach(t *testing.T) {
	cases := []struct {
		foreground, dryRun, stdoutTerm, want bool
	}{
		{false, false, false, false},
		{false, false, true, true},
		{false, true, false, false},
		{false, true, true, false},
		{true, false, false, false},
		{true, false, true, false},
		{true, true, false, false},
		{true, true, true, false},
	}
	for _, c := range cases {
		if got := shouldDetach(c.foreground, c.dryRun, c.stdoutTerm); got != c.want {
			t.Errorf("shouldDetach(%v, %v, %v) = %v, want %v",
				c.foreground, c.dryRun, c.stdoutTerm, got, c.want)
		}
	}
}

func TestSpawnDetachedNewSession(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".factory", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	// sh ignores the trailing --foreground: it lands in $1.
	pid, err := spawnDetached(root, "/bin/sh", []string{"-c", "sleep 2", "x"})
	if err != nil {
		t.Fatalf("spawnDetached: %v", err)
	}
	defer syscall.Kill(pid, syscall.SIGKILL)
	sid, err := unix.Getsid(pid)
	if err != nil {
		t.Fatalf("getsid(%d): %v", pid, err)
	}
	if sid != pid {
		t.Errorf("session id = %d, want %d (own leader)", sid, pid)
	}
}

func TestRunUsageMentionsForeground(t *testing.T) {
	cmd, ok := commands["run"]
	if !ok {
		t.Fatal(`commands["run"] is missing`)
	}
	if !strings.Contains(cmd.usage, "--foreground") {
		t.Errorf("run usage %q does not mention --foreground", cmd.usage)
	}
	var found bool
	for _, b := range cmd.bools {
		if b == "foreground" {
			found = true
		}
	}
	if !found {
		t.Errorf("run bools %v do not contain foreground", cmd.bools)
	}
}
