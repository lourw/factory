package factory

import (
	"errors"
	"fmt"
	"time"
)

func cmdLand(a Args) {
	s := cur()
	landed := false
	if pid := activeRun(s.root); pid != 0 {
		fmt.Printf("a factory run is active (pid %d); queued the land, waiting for it to finish its current merge (up to 30m)\n", pid)
		nonce, rerr := requestLand(s)
		check(rerr)
		msg, err := waitLand(s, nonce, 30*time.Minute, time.Second, func() bool { return activeRun(s.root) != 0 })
		switch {
		case errors.Is(err, errRunEnded):
			fmt.Println("the run ended; landing directly")
		case err != nil:
			die("land via the active run failed: %v", err)
		default:
			fmt.Println(msg)
			landed = true
		}
	}
	if !landed {
		if err := landFactory(s, func(format string, a ...any) { fmt.Printf(format+"\n", a...) }); err != nil {
			die("%v", err)
		}
	}
	if a.Bools["push"] {
		mb := mainBranch(s)
		remote := s.cfg("remote", "origin")
		if out, ok := gitRun(s.root, "push", remote, mb); !ok {
			die("git push %s %s failed: %s", remote, mb, out)
		}
		fmt.Println(pushedLine(mb, remote))
	}
}

func teardownLand(s *Store, tmp string) {
	removeWorktree(s.root, tmp)
	gitRun(s.root, "worktree", "prune")
}

func cmdGC(a Args) {
	s := cur()
	n := gc(s, a.Bools["needs-you"], false)
	fmt.Printf("gc: %d worktree(s) removed\n", n)
}
