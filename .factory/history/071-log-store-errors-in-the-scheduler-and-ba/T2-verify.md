Verdict: PASS

## AC check
- AC1: ⚠️ weak test — `TestSchedulerBacksOffOnClosedDB` (run_store_err_test.go:61) proves activate()/launch() return (non-Err forms would `die`-panic and fail the test), log contains `store error`, `backingOff()` true, `running` empty. But the main-loop half ("launches nothing while backing off, waits out the backoff") has no test; that logic lives in cmd_run.go:139-164, predates this commit (T1), unchanged here, and reads correct: `!r.backingOff()` gates activate/launch, and the no-running-jobs branch waits `time.Until(backoffUntil)` instead of breaking.
- AC2: ⚠️ weak test — `TestStoreErrBacksOffAndStops` proves 5 consecutive errors → `stopping` + `stopping: 5 store errors in a row` log, and `storeOK()` resets the count. But the AC's "a successful scheduling pass resets" wiring (launch()'s `clean` flag → `r.storeOK()`, scheduler.go:205,227) is untested: deleting scheduler.go:227-229 fails no test.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/scheduler.go:227`: launch()'s clean-pass reset is untested (see AC2). Add a test: seed `r.storeErrs=3` (or one closed-query error), run `r.launch()` on a healthy store, assert `r.storeErrs == 0`.
- [nit] `internal/factory/decision.go:80`: nextAction/staleGate/missingPackets were moved from scheduler.go to decision.go, not asked for by the packet ("~80 changed lines in scheduler.go"); total churn is ~390 lines. I diffed old vs new bodies line-by-line: behavior-preserving except error plumbing, and no forbidden file (jobs.go, merge.go, groomCandidate) was touched — hence nit, not blocking.

Checked: all 6 packet Do items implemented; every store call in scheduler.go is now an Err form (rg confirms); freeSlot callers (scheduler.go:57, recover.go:25) handle the error; dryRun changed only for compilation; non-error log strings unchanged; no leftover debug code. `factory test internal/factory/run_store_err_test.go` PASS; `factory test internal/factory/...` PASS; `factory gate --item 71 --task 2` PASS (format/lint/test/build).
