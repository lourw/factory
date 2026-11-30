package factory

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"factory/internal/tui"
)

// cmdAttach follows the active run's log, or shows the tail of the last
// run's log when no run is active.
func cmdAttach(a Args) {
	s := cur()
	pid, log := activeRunLog(s.root)
	w, flush := attachOut()
	switch {
	case pid == 0:
		attachIdle(s.root, w)
	case log == "":
		fmt.Println(st(tui.Gray, "factory run active (pid ") + st(tui.Bold, fmt.Sprint(pid)) +
			st(tui.Gray, ") but its log path is unknown"))
	default:
		fmt.Println(st(tui.Gray, "attached to factory run (pid ") + st(tui.Bold, fmt.Sprint(pid)) +
			st(tui.Gray, "); Ctrl-C detaches, ") + st(tui.Cyan, "factory stop") + st(tui.Gray, " stops it"))
		check(followLog(log, w, func() bool {
			p, _ := activeRunLog(s.root)
			return p == pid
		}, 250*time.Millisecond))
	}
	flush()
}

// attachOut returns the writer for the attached view plus a flush func to
// call when following ends. When styled, log lines pass through
// styleLogLine; otherwise output goes straight to stdout.
func attachOut() (io.Writer, func()) {
	if !styled {
		return os.Stdout, func() {}
	}
	lw := &lineWriter{w: os.Stdout, fn: styleLogLine}
	return lw, func() { lw.Flush() }
}

// attachIdle reports that no run is active and prints the last 40 lines of
// the newest run log, if any.
func attachIdle(root string, w io.Writer) {
	p := latestRunLog(root)
	if p == "" {
		fmt.Fprintln(w, st(tui.Gray, "no factory run active"))
		return
	}
	fmt.Fprintln(w, st(tui.Gray, "no factory run active; last log: "+p))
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

// lineWriter wraps an io.Writer and passes each complete line through fn
// before writing it, holding back a trailing partial line until its newline
// arrives or Flush is called.
type lineWriter struct {
	w   io.Writer
	fn  func(string) string
	buf []byte
}

func (l *lineWriter) Write(p []byte) (int, error) {
	l.buf = append(l.buf, p...)
	for {
		i := bytes.IndexByte(l.buf, '\n')
		if i < 0 {
			break
		}
		if _, err := io.WriteString(l.w, l.fn(string(l.buf[:i]))+"\n"); err != nil {
			return len(p), err
		}
		l.buf = l.buf[i+1:]
	}
	return len(p), nil
}

// Flush writes any held-back partial line, without a trailing newline.
func (l *lineWriter) Flush() error {
	if len(l.buf) == 0 {
		return nil
	}
	_, err := io.WriteString(l.w, l.fn(string(l.buf)))
	l.buf = l.buf[:0]
	return err
}
