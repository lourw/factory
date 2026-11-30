package factory

import "os"

// budget is the context budget for agents, chosen by backend.
type budget struct {
	Backend     string
	TaskLines   int    // ceiling on changed lines per task (smaller is better)
	Reading     string // reading rule injected into briefs
	ReportLines int    // per-task report lines in a brief's Earlier tasks
	InlineLines int    // Read-first code lines inlined into a build brief
}

// budgetFor returns the profile for the effective backend:
// env FACTORY_BACKEND, else config backend, else opencode.
func budgetFor(s *Store) budget {
	b := os.Getenv("FACTORY_BACKEND")
	if b == "" {
		b = s.cfg("backend", "opencode")
	}
	if b == "claude" {
		return budget{b, 200, "large: ~100-line windows; whole files only under ~200 lines; stay in scope", 8, 400}
	}
	return budget{"opencode", 80, "small: packet refs only; else `rg -n` + ~60-line windows; no whole files >300 lines", 4, 120}
}
