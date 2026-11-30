Verdict: PASS

## AC check
- AC2: ✅ `TestRetroJobUnchangedBumpsMap` (retro_test.go:89) asserts dry-run prints `would run retro` (run.go:755-757) and that `DECISION: unchanged` bumps the map's timestamp past its old value via the UPDATE in `retroJob` (run.go:1120-1123); removing either line fails the test. Launch wiring (`launch` appends prio-4 retro action and sets `r.retroDone`, run.go:535-536, 560-562) verified by inspection: exact packet shape, mirrors the plan-backlog pattern; `retroCandidate` gating is tested in `TestRetroCandidate`.

## Test runs
- `factory test internal/factory/retro_test.go` → PASS (expands to `go test ./internal/factory`, whole package incl. new test).
- `factory gate --item 64 --task 2` → GATE: PASS (format/lint/test/build; content-unchanged cache of the builder's passing run).

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:535`: the `launch()` wiring itself has no direct test — deleting the `retroCandidate` append block would not fail any test (dry-run and `retroJob` are tested around it, never through `launch()`). Consistent with the existing codebase (no test calls `launch()` for the plan-backlog path either) and the packet prescribed exactly this test set, so non-blocking.
- Checked, clean: lock discipline matches the existing `groomed` pattern (all `retroDone` reads/writes on the main loop goroutine); `runJob`/`agent` handle the synthesized ID-0 `retroItem` fine (log dir only); UPDATE's WHERE matches the map doc key (`putDoc(...,0,0)`); diff touches only run.go + retro_test.go (~45 lines), brief/groomJob/summary untouched; no leftover debug code.
