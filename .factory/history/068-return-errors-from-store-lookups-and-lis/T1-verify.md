Verdict: PASS

## AC check
- AC1: ✅ TestStoreLookupsReturnErrors (store_err_test.go:9) asserts exact `no item '999'`, exact `no task T9 in 001`, contains `bad task ref 'x'`, prefix `bad status 'bogus'`, plus status-unchanged after failed setStatusErr. Messages are byte-identical to the old die formats (diff confirms identical format strings/args); check(err)→die("%v", err) reproduces Main's output. Focused test passes.
- AC3: ✅ for T1 scope. die/check/git/dieError and the six new wrappers (exec/item/event/setStatus/taskN/task) are in cmd_must.go and gone from store.go (rg confirms sole definitions). No caller outside store.go touched; gate PASS (format/lint/test/build) proves callers and tests compile unchanged, and dieError recover sites (main.go:235, scheduler.go:128, jobcrash_test.go:109) resolve to the moved type.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/store.go:405`: AC3's parenthetical also names items/itemsWithStatus/tasks/agentSessions/runningJobs/addRunningJob/mergedSince as cmd_must.go residents; these still live in store.go and call check(). The packet explicitly defers list queries to T2 (T1 has no Err forms to wrap them), so this is an AC-wording artifact, not a T1 violation — suggest scoping AC3's list to the six converted wrappers and letting T2 move the rest.
- [nit] `internal/factory/store_err_test.go:9`: taskErr's propagation of taskNErr (taskErr(it, "x") → `bad task ref 'x'`) is not asserted; correct in code (store.go taskErr), so a future regression there would slip through.

Verified against commit c6c782c (HEAD, clean worktree). `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 68 --task 1` PASS. No tautological tests, no leftover debug code; setStatusErr returns the first error (validate → update → event) in the old order.
