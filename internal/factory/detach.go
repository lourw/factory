package factory

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// isTerminal reports whether f is attached to a character device (a tty).
func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// shouldDetach reports whether `factory run` should restart itself in the
// background: only when stdout is a terminal and neither --foreground nor
// --dry-run was given.
func shouldDetach(foreground, dryRun, stdoutTerm bool) bool {
	return stdoutTerm && !foreground && !dryRun
}

// spawnDetached starts `<exe args... --foreground>` in a new session with
// stdin and stdout on /dev/null and stderr appended to
// .factory/logs/run-detached.err under root. It returns the child's pid.
func spawnDetached(root, exe string, args []string) (int, error) {
	devNull, err := os.OpenFile("/dev/null", os.O_RDWR, 0)
	if err != nil {
		return 0, err
	}
	defer devNull.Close()
	ef, err := os.OpenFile(filepath.Join(root, ".factory", "logs", "run-detached.err"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer ef.Close()
	cmd := exec.Command(exe, append(args, "--foreground")...)
	cmd.Dir = root
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = ef
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	// Reap the child when it exits: a zombie would still pass kill(pid, 0)
	// and keep the auto-attach alive forever. Do not call Release().
	go cmd.Wait()
	return cmd.Process.Pid, nil
}
