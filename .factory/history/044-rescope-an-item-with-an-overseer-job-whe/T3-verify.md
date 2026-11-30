Verdict: PASS

## AC check
- AC2: ✅ TestNextActionRescopesBlocked covers all three legs: blocked→"rescope" (would have been "park: T1 blocked..." pre-commit), rescopes=2→"needs you" prefix, and failed/fixes=2 dry→"rescope" (fails with "park: no runnable task" if the `ts[i].Status = "blocked"` snapshot write at run.go:506 were removed). block() at run.go:1007-1011 is UPDATE+event+log only, no park; all four former blockAndPark callers updated (grep: zero references left).
- AC3: ⚠️ weak test — the dry-mode label proves the ≥2-rescopes branch is chosen, but the non-dry wiring (needsYou at run.go:531 and rescopeJob's give-up at run.go:1043) has no test that would fail if it broke; needsYou itself (backlog, slot=0, worktree kept) is T2-tested. The packet explicitly scoped tests to the three dry assertions, so not blocking.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:1020-1050`: rescopeJob has zero test coverage — the rescopes increment (1032), the agentDied-retry-before-count path (1025-1028), and the fixes=0 reset (1047) are unverifiable by test. Acceptable per packet ("Verify" listed only nextAction cases); a fake-agent test for rescopeJob would close the AC3 gap.
- [nit] `internal/factory/run.go:1029-1031`: the `agentAnswered` call exceeds the packet's literal wording, but mirrors buildJob's pattern (run.go:906-908) and correctly clears stale death counts; no action needed.

Verified: `factory test run_test.go` PASS; `factory gate --item 44 --task 3` PASS (format/lint/test/build). Constraint check: the other s.park sites (staleGate, refreshJob, groomJob, judge, merge) are untouched in the diff; test/e2e/run.sh not touched. agentDied semantics (true=retry) are used correctly: death retries without counting the rescope, exhaustion falls through to needsYou with reason "-".
