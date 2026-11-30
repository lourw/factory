package factory

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"factory/internal/tui"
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

// detachRun restarts `factory run` in the background (via spawnDetached),
// waits for the child to take the run lock, prints how to follow it, then
// tails its log. Ctrl-C detaches the follower without stopping the run.
func detachRun(s *Store) {
	if pid := activeRun(s.root); pid != 0 {
		die("a factory run is already active (pid %d); factory attach to follow", pid)
	}
	exe, _ := os.Executable()
	check(os.MkdirAll(filepath.Join(s.root, ".factory", "logs"), 0o755))
	pid, err := spawnDetached(s.root, exe, os.Args[1:])
	check(err)
	errLog := filepath.Join(s.root, ".factory", "logs", "run-detached.err")
	// Wait (≤ 10s) for the child to acquire the run lock and record its log.
	logPath := ""
	for i := 0; i < 100 && logPath == ""; i++ {
		if p, lp := activeRunLog(s.root); p == pid && lp != "" {
			logPath = lp
			break
		}
		if syscall.Kill(pid, 0) != nil {
			b, _ := os.ReadFile(errLog)
			fmt.Println(lastLines(string(b), 20))
			os.Exit(1)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if logPath == "" { // the child never took the lock within 10s
		b, _ := os.ReadFile(errLog)
		fmt.Printf("the background run (pid %d) did not start within 10s:\n%s\n", pid, lastLines(string(b), 20))
		os.Exit(1)
	}
	fmt.Println(st(tui.Gray, "factory run started in the background (pid ") + st(tui.Bold, fmt.Sprint(pid)) +
		st(tui.Gray, "); log: "+logPath))
	fmt.Println(st(tui.Gray, "Ctrl-C detaches (the run keeps going); ") + st(tui.Cyan, "factory attach") +
		st(tui.Gray, " re-attaches; ") + st(tui.Cyan, "factory stop") + st(tui.Gray, " stops it"))
	w, done := attachOut(s, pid)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT)
	go func() {
		<-sig
		done() // flush pending bytes and clear the status block before printing
		fmt.Println(st(tui.Gray, "detached; run continues (pid ") + st(tui.Bold, fmt.Sprint(pid)) + st(tui.Gray, ")"))
		os.Exit(0)
	}()
	check(followLog(logPath, w, func() bool {
		p, _ := activeRunLog(s.root)
		return p == pid
	}, 250*time.Millisecond))
	done()
}
