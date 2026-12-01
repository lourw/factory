Verdict: PASS

## AC check
- AC2: ✅ TestStoreListsReturnErrors (store_err_test.go:30) closes the db and asserts non-nil errors from itemsWithStatusErr, tasksErr, agentSessionsErr, runningJobsErr, mergedSinceErr; itemsErr is covered transitively (both itemsWithStatusErr and mergedSinceErr delegate to it, store.go:405/430/773). If any reverted to check/die, the test panics or hits t.Fatal — not tautological. addRunningJobErr (store.go:491) correctly returns Exec/LastInsertId errors but is only covered by code inspection (see nit).
- AC3: ✅ cmd_must.go defines die, check, git plus all exiting wrappers (exec, item, task, taskN, setStatus, event, items, itemsWithStatus, tasks, agentSessions, runningJobs, addRunningJob, mergedSince); rg over store.go shows none of these defined there. Gate (format, lint, test, build) PASS proves callers outside store.go (runner.go, scheduler.go, recover.go) and existing tests compile unchanged.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/store_err_test.go:30`: addRunningJobErr is not exercised (packet's Verify list also omitted it). Scenario: a future change reintroduces check(err) in addRunningJobErr and no test fails. Fix: add `if _, err := s.addRunningJobErr(1,"l","a"); err == nil { t.Fatal(...) }`.
- [nit] `internal/factory/store.go:465,490,505,772`: doc comments still name the old functions ("agentSessions lists...", "addRunningJob records...", "runningJobs lists...", "mergedSince lists..."). Update names while nearby code changes.

Notes (not findings): diff is confined to the three packet files; refreshItemStatus/markRerun/park and openStore/registry untouched per constraints. `factory test internal/factory` (packet wording) fails with "./internal [setup failed]" because internal/ itself has no Go files — harness arg quirk; `factory test internal/factory/store_err_test.go` and `factory test TestStoreListsReturnErrors` both PASS, as does the full gate.
