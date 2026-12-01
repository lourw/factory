Verdict: PASS

## AC check
- AC3: ✅ `missingPackets` (scheduler.go:225) is the sole implementation — `rg -n 'Status == "todo" && .*getDoc\("task"' internal/factory` matches only scheduler.go:228 inside it. Callers: nextAction (scheduler.go:249), planJob (jobs.go:36), and now readyWithoutPlanning (runner.go:213). Proven by TestMissingPackets (format + status filtering) and TestReadyWithoutPlanning (false while todo task has no packet, true once packet exists, both dry and non-dry). Both tests pass unchanged; not tautological — removing the check flips the first assertion.

## Evidence
- `factory test internal/factory/groom_test.go`: PASS
- `factory gate --item 67 --task 4`: PASS (format, lint, test, build)
- Diff touches only runner.go:213-217; missingPackets, nextAction, planJob, decision/apply code untouched (out-of-scope respected). Display-only "no packet" flags in cmd_pm.go/cmd_doc.go left alone.
- Semantics preserved: same task list, same condition; only difference is missingPackets no longer short-circuits on first miss (extra getDoc reads at worst, no behavior change).

## Findings
- none
