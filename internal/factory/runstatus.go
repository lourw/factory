package factory

import (
	"fmt"
	"strconv"
	"time"

	"factory/internal/tui"
)

// spinFrames are the braille spinner frames, advanced every 250ms.
var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// runStatusLines renders the attach status block from DB state:
// a header line, then one line per running job in item-id order.
func runStatusLines(s *Store, pid int, now time.Time) []string {
	slots, _ := strconv.Atoi(s.meta("run_slots"))
	sec, _ := strconv.ParseFloat(s.meta("run_started"), 64)
	started := time.Unix(int64(sec), 0)
	if sec == 0 {
		started = now
	}
	jobs, err := s.runningJobsErr()
	if err != nil {
		return []string{st(tui.Bold, "factory run") +
			fmt.Sprintf(" · pid %d · ", pid) + st(tui.Yellow, "store error: "+err.Error())}
	}
	lines := []string{st(tui.Bold, "factory run") +
		fmt.Sprintf(" · pid %d · %d/%d slots busy · up %s", pid, len(jobs), slots, fmtElapsed(now.Sub(started)))}
	if len(jobs) == 0 {
		return append(lines, "  "+st(tui.Gray, "idle"))
	}
	frame := spinFrames[now.UnixMilli()/250%10]
	for _, j := range jobs {
		it := retroItem // the overseer's retro job has no item row (id 0)
		if j.ItemID != 0 {
			li, err := s.itemErr(strconv.Itoa(j.ItemID))
			if err != nil {
				lines = append(lines, "  "+st(tui.Yellow, j.Label+" · item lookup failed: "+err.Error()))
				continue
			}
			it = li
		}
		js := time.Unix(0, int64(j.Started*1e9))
		lines = append(lines, "  "+st(tui.Cyan, frame)+" "+st(tui.Cyan, tag(it))+" "+j.Label+
			st(tui.Gray, " · "+j.Agent+" · "+fmtElapsed(now.Sub(js))))
	}
	return lines
}
