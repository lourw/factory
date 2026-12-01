Verdict: PASS

## AC check
- AC3: ✅ `missingPackets(s *Store, it Item, ts []Task) []string` at scheduler.go:225 matches the packet body exactly and sits next to `nextAction`. Both callers use it: scheduler.go:263 (nextAction, `if len(missing) > 0` block unchanged) and jobs.go:36 (planJob, rest unchanged). No duplicate of the scan was introduced or left in the two scoped functions. `TestMissingPackets` (groom_test.go:262) covers todo+packet (T1), todo no-packet (T2), verified no-packet (T3) → asserts `["T2"]`; fails on status-filter break, packet-check break, or empty result — discriminating, not tautological. Gate (format/lint/test/build) PASS at 7f6f6a32bc10, so the test compiled and ran within the suite.

## Findings
- [nit] `internal/factory/runner.go:214`: `readyWithoutPlanning` still contains the same `t.Status == "todo" && getDoc("task",...) == ""` scan. Pre-existing (present in parent commit) and outside the packet's Do list, so not blocking; a follow-up could reuse `missingPackets` there to satisfy a stricter reading of "only place that scan exists".
- [nit] Tooling: `factory test <pattern>` prints `PASS test_focused (0s)` even for a nonexistent pattern (verified with `TestNoSuchTestZZZ`), and `.factory/logs/` was absent, so focused-test passes are vacuous; gate PASS was used as the real signal.

Scope: diff touches exactly the 3 files named (~30 lines); no leftover debug code; `fmt` import in jobs.go still needed (fmt.Sprintf at line 25).
