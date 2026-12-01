## Goal
Remove the last inline copy of the "todo task without a packet" scan so `missingPackets` is its only implementation (AC3: "is the only place that scan exists"). Behavior is unchanged.

## Context
Feature 067 extracted helper `missingPackets(s *Store, it Item, ts []Task) []string` at internal/factory/scheduler.go:224-233; `nextAction` (internal/factory/scheduler.go:249) and `planJob` (internal/factory/jobs.go:36) already call it. But `readyWithoutPlanning` still scans inline.

## Change
File: internal/factory/runner.go, in `readyWithoutPlanning` (starts line 195), lines 213-217 currently read:

	for _, t := range r.s.tasks(it) {
		if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == "" {
			return false
		}
	}

Replace that whole loop with:

	if len(missingPackets(r.s, it, r.s.tasks(it))) > 0 {
		return false
	}

Keep surrounding lines (the readyProblems/staleCount check above, the `if dry` below) untouched.

## Test
No new test: existing `TestReadyWithoutPlanning` (internal/factory/groom_test.go:203) already asserts false while a todo task has no packet (lines 210-212) and true once the packet exists (line 230). It must pass unchanged.

Verify: `factory test internal/factory/groom_test.go` green, `factory gate` PASS, and `rg -n 'Status == "todo" && .*getDoc\("task"' internal/factory` matches only inside `missingPackets` (scheduler.go:228).

## Out of scope
Do not modify `missingPackets`, `nextAction`, `planJob`, or any decision/apply code. The display-only "no packet" flags in cmd_pm.go:213 and cmd_doc.go check packets regardless of task status — different scan, leave them alone.
