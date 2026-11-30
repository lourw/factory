Verdict: PASS

## AC check
- AC1: ✅ TestWaitingNote (requires_test.go:62) asserts nextFor returns exact `waits on 001 (starts automatically once they merge)` and `blocked: requires parked 001`, plus the dropped and merged (empty) cases; waitingNote (store.go:488-501) checks every unmet req for parked/dropped before falling through to the waits-on string.
- AC2: ✅ TestShowRequiresLine (requires_test.go:85) asserts `requires: 001 ready` and `""` with no requires; requiresLine (cmd_pm.go:134) joins each id with its status and is called from showItem (cmd_pm.go:167), which cmdShow (cmd_human.go:333) invokes for `factory show`.
- AC3: ✅ TestSummaryWaiting (requires_test.go:99) runs r.summary() into a log file and asserts `waiting (1):`, the per-item line `  002 B: waits on 001`, and that the waiting block appears before `remaining:`; implementation at run.go:1200-1216 matches.

## Fix review
- Only change: requires_test.go:104 `newRunner(s, 1, 1)` → `newRunner(s, 1)`. Pre-merge signature was `newRunner(s, slots, features int)`; post-merge is `newRunner(s, slots int)` (features merged into slots). Old call meant slots=1, features=1; new call keeps slots=1 and the test never exercised features, so semantics are preserved. No reverts; the merged newRunner and all feature code kept.

## Tests
- `factory gate --item 39 --task 3`: PASS (format, lint, test, build).
- `factory test requires_test.go`: PASS test_focused.

## Findings
- [nit] `internal/factory/requires_test.go:91`: AC2's example shows multiple requirements (`requires: 004 merged, 006 ready`) but only the single-requirement case is asserted; the multi-id join (cmd_pm.go:139-153) is untested. Scenario: a regression in the `", "` join or per-id status lookup would pass. Fix: add a two-requirement case (one merged, one ready).

No blocking findings: no scope creep (1-line diff), no leftover debug code, no tautological tests (each asserts exact literal output and would fail if the behavior regressed).
