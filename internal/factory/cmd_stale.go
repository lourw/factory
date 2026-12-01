package factory

import (
	"fmt"
	"strings"
)

// staleCount is the number of refs in an item's todo tasks that need a model to refresh.
func (s *Store) staleCount(it Item) int {
	if it.Status == "merged" || it.Status == "dropped" {
		return 0
	}
	n := 0
	for _, t := range s.tasks(it) {
		if t.Status == "todo" {
			n += len(needsModel(s.checkTask(it.ID, t.N, false)))
		}
	}
	return n
}

// staleReport lists non-ok refs of todo tasks (fixing shifted ones). Returns lines and the count needing a model.
func staleReport(s *Store, items []Item) ([]string, int) {
	var lines []string
	need := 0
	for _, it := range items {
		for _, t := range s.tasks(it) {
			if t.Status != "todo" {
				continue
			}
			for _, r := range s.checkTask(it.ID, t.N, true) {
				switch r.State {
				case "ok":
					continue
				case "shifted":
					lines = append(lines, fmt.Sprintf("%s T%d fixed        %s  (%s)", fid(it.ID), t.N, r.Ref.Raw, r.Detail))
				default:
					need++
					detail := r.Detail
					if by := r.changedBy(s); by != "" {
						detail = strings.TrimSpace(detail + " by " + by)
					}
					lines = append(lines, fmt.Sprintf("%s T%d %-12s %s  (%s)", fid(it.ID), t.N, r.State, r.Ref.Raw, orDash(detail)))
				}
			}
		}
	}
	return lines, need
}

func cmdStale(a Args) {
	for _, p := range projectsFor(a.Bools["all"]) {
		var items []Item
		if ref := a.pos(0); ref != "" && !a.Bools["all"] {
			items = []Item{p.s.item(ref)}
		} else {
			items = p.s.itemsWithStatus([]string{"backlog", "ready", "building"})
		}
		lines, need := staleReport(p.s, items)
		if a.Bools["all"] {
			fmt.Printf("== %s\n", p.root)
		}
		for _, l := range lines {
			fmt.Println(l)
		}
		if need > 0 {
			fmt.Printf("%d ref(s) need a model: factory brief refresh <item> T<n>\n", need)
		} else if len(lines) == 0 {
			fmt.Println("no stale packets")
		}
	}
}

func briefRefresh(s *Store, it Item, t Task) string {
	results := needsModel(s.checkTask(it.ID, t.N, true))
	head := refBase(s)
	parts := []string{
		fmt.Sprintf("# Refresh brief: %s T%d: %s", fid(it.ID), t.N, t.Title),
		"Other features merged since this packet was written; some code it points at changed.",
		section("Current packet", s.getDoc("task", it.ID, t.N)),
	}
	if len(results) == 0 {
		parts = append(parts, "## Broken refs\n(none: the packet is current)")
	}
	for _, r := range results {
		head := fmt.Sprintf("## %s: %s", r.State, r.Ref.Raw)
		if by := r.changedBy(s); by != "" {
			head += "  (changed by " + by + ")"
		}
		body := r.Detail
		if r.State != "missing" {
			body = strings.TrimSpace(body + "\n```diff\n" + relevantHunks(s, r.Ref, r.NewCommit) + "\n```")
		}
		parts = append(parts, head+"\n"+orDash(body))
	}
	parts = append(parts,
		fmt.Sprintf("## Your job\nRewrite the packet so every ref matches the code at `%s` (the factory tip). Keep the task's scope, goal and test identical: only update refs, line ranges and instructions the change invalidated. Read the new code narrowly (`git show %s:<path> | sed -n 'A,Bp'`).", short(head), short(head)),
		fmt.Sprintf("## Commands\nfactory write task %d T%d <<'EOF'\n...full packet...\nEOF\n\n## Return (end your reply with exactly)\nDECISION: refreshed | needs-human\nREASON: <one line>", it.ID, t.N))
	return strings.Join(parts, "\n\n")
}
