Verdict: PASS

## AC check
- AC1: ✅ TestAgentDiedRetriesThenGivesUp proves agentDied returns true,true,false across consecutive deaths (run_test.go:9-14). Code read confirms the wiring: buildJob's default branch reaches `if r.agentDied(it, label) { return }` (run.go:913-915) only on a clean worktree — the "work left in worktree → continue" path (run.go:905-912) is untouched — and returns before blockAndPark, leaving the task `todo`; nextAction's nextRunnable branch (run.go:518-523) then reschedules the build. agentAnswered clears the count when any STATUS block arrives (run.go:896-898).
- AC3: ✅ 3rd consecutive death returns false (proven by the test, run_test.go:12-14) and falls through to the existing `r.blockAndPark(... "builder returned no STATUS block ...")` (run.go:916). Give-up path unchanged.

## Tests
- `factory test internal/factory/run_test.go`: PASS. `factory gate --item 43 --task 1`: PASS (format, lint, test, build).
- Test is not tautological: it would fail on off-by-one (`<=`), a missing reset after give-up, a missing reset in agentAnswered, or key collisions across labels.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:913`: in fix mode the give-up can arrive earlier than 3 deaths — buildJob increments `fixes` before launching (run.go:880-881), so nextAction's pre-existing `t.Fixes >= 2` cap (run.go:500-505) blocks+parks after 2 fix deaths, before agentDied's 3rd strike. Outcome is still a give-up (blocked + park), and the packet prescribed this mechanism, so not blocking.
- [nit] No integration test covers the buildJob wiring itself (return-without-park vs blockAndPark); only the unit-level counter is tested. The packet's Verify section asked for exactly this unit test, so this meets the packet.

## Scope
Diff touches only run.go (+43) and the new run_test.go (+25); verifyJob/judgeJob, park logic, and acd2e24's crashes/crashedOut/recover code are untouched. deaths map is mu-guarded per the crashes pattern; log call happens outside the lock.
