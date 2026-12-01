package factory

import (
	"fmt"
	"time"

	"factory/internal/tui"
)

// cmdAttach follows the active run's log, or shows the tail of the last
// run's log when no run is active.
func cmdAttach(a Args) {
	s := cur()
	pid, log := activeRunLog(s.root)
	w, done := attachOut(s, pid)
	switch {
	case pid == 0:
		attachIdle(s.root, w)
	case log == "":
		fmt.Fprintln(w, st(tui.Gray, "factory run active (pid ")+st(tui.Bold, fmt.Sprint(pid))+
			st(tui.Gray, ") but its log path is unknown"))
	default:
		fmt.Fprintln(w, st(tui.Gray, "attached to factory run (pid ")+st(tui.Bold, fmt.Sprint(pid))+
			st(tui.Gray, "); Ctrl-C detaches, ")+st(tui.Cyan, "factory stop")+st(tui.Gray, " stops it"))
		check(followLog(log, w, func() bool {
			p, _ := activeRunLog(s.root)
			return p == pid
		}, 250*time.Millisecond))
	}
	done()
}
