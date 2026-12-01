Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: replaced `exec`/`item`/`event`/`setStatus`/`taskN`/`task` with error-returning `execErr`/`itemErr`/`eventErr`/`setStatusErr`/`taskNErr`/`taskErr` (same bodies, same messages byte-identical; `setStatusErr` returns the first error and `eventErr` goes through `execErr`). Removed `dieError`, `die`, `check` and `git` (moved).
- `internal/factory/cmd_must.go` (new): file comment limiting calls to commands; `dieError`, `die`, `check`, `git` moved unchanged; one-line exiting wrappers `exec`, `item`, `event`, `setStatus`, `taskN`, `task` with the old names/signatures delegating to the Err forms via `check`.
- `internal/factory/store_err_test.go` (new): `TestStoreLookupsReturnErrors`.
## Tests
- `TestStoreLookupsReturnErrors` in `internal/factory/store_err_test.go`: proves `itemErr("999")` → exactly `no item '999'`, `taskNErr("x")` contains `bad task ref 'x'`, `taskErr(it,"T9")` → exactly `no task T9 in 001`, `setStatusErr(it,"bogus","")` starts with `bad status 'bogus'` and leaves the item's status unchanged.
- `factory test internal/factory/...` PASS; full gate PASS on first attempt; existing callers and tests compile unchanged (all wrappers keep old signatures).
## Follow-ups
- AC3 also lists `items`, `itemsWithStatus`, `tasks`, `agentSessions`, `runningJobs`, `addRunningJob`, `mergedSince` in cmd_must.go; the packet explicitly scopes list queries to T2, so they still live in store.go (calling `check`) and should move with their Err forms in T2.
- `factory test internal/factory` (directory arg) resolves to `./internal` and reports `[setup failed]`; `internal/factory/...` works. Harness quirk, not a code issue.
