Verdict: PASS

## AC check
- AC1: ✅ `TestJobsLogStoreErrors` (run_store_err_test.go:86) builds a runner with a temp logFile, closes the DB, calls `r.failRound(it, tk, "boom", true)` and `r.block(it, tk, "nope")`, then asserts the log contains `store error`. Non-tautological: the old forms (`s.putDoc`/`s.exec` in cmd_must.go:29) panic via `die` with no recover on the direct call path, so the pre-commit code crashes the test; and only `storeErr` (runner.go:125) emits `store error`. Focused run + gate PASS.

## Packet conformance
- All nine exiting forms replaced in jobs.go; `rg` of committed jobs.go finds zero remaining `exec|task|tasks|event|setStatus|putDoc|refreshItemStatus|needsYou(` or `r.reload(` calls; every replacement is followed by `storeErr(...) → return` (36 storeErr sites).
- `reloadErr` added directly after `reload` in runner.go:164, exactly as specified.
- `changedDuring` returns true (discards result) when `taskErr` fails, after `storeErr` (jobs.go:217-220). ✅
- `failRound`/`block` return on the first error. ✅
- Constraint honored: merge.go, agent.go, integration.go untouched (stat: 3 files).

## Findings
- [nit] `internal/factory/jobs.go:380-395`: judgeJob's switch was restructured into a shared `why` variable, contributing to ~200 changed lines vs the packet's "~80" estimate. Behavior verified equivalent (default case = preserved initial `why`; merge case's added `return` ends the function either way); no action needed.
- [nit] Test exercises only `failRound`/`block`; the plan/groom/build/verify/rescope/judge conversions rely on the same pattern untested — matches the packet's Verify section, noted for T2's sake.

No blocking issues.
