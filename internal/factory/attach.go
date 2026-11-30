package factory

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// cmdAttach follows the active run's log, or shows the tail of the last
// run's log when no run is active.
func cmdAttach(a Args) {
	s := cur()
	pid, log := activeRunLog(s.root)
	switch {
	case pid == 0:
		attachIdle(s.root, os.Stdout)
	case log == "":
		fmt.Printf("factory run active (pid %d) but its log path is unknown\n", pid)
	default:
		fmt.Printf("attached to factory run (pid %d); Ctrl-C detaches, factory stop stops it\n", pid)
		check(followLog(log, os.Stdout, func() bool {
			p, _ := activeRunLog(s.root)
			return p == pid
		}, 250*time.Millisecond))
	}
}

// attachIdle reports that no run is active and prints the last 40 lines of
// the newest run log, if any.
func attachIdle(root string, w io.Writer) {
	p := latestRunLog(root)
	if p == "" {
		fmt.Fprintln(w, "no factory run active")
		return
	}
	fmt.Fprintf(w, "no factory run active; last log: %s\n", p)
	b, err := os.ReadFile(p)
	if err == nil && len(b) > 0 {
		fmt.Fprint(w, lastLines(string(b), 40)+"\n")
	}
}

// latestRunLog returns the newest .factory/logs/run-*.log under root, or "".
// Timestamped names sort chronologically.
func latestRunLog(root string) string {
	m, _ := filepath.Glob(filepath.Join(root, ".factory", "logs", "run-*.log"))
	if len(m) == 0 {
		return ""
	}
	sort.Strings(m)
	return m[len(m)-1]
}

// followLog writes the contents of the log at path to w, then keeps writing
// bytes appended to it, polling every poll, until alive reports false and the
// file is fully drained. alive is checked before each copy so the final bytes
// written by a run that has just exited are never dropped.
func followLog(path string, w io.Writer, alive func() bool, poll time.Duration) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(w, f); err != nil {
		return err
	}
	for {
		a := alive()
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
		if !a {
			return nil
		}
		time.Sleep(poll)
	}
}
