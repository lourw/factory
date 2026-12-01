Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: converted the list queries to error-returning Err forms — `itemsErr(where string, args ...any) ([]Item, error)`, `itemsWithStatusErr(sts []string) ([]Item, error)`, `tasksErr(it Item) ([]Task, error)`, `agentSessionsErr() ([]string, error)`, `addRunningJobErr(itemID int, label, agent string) (int64, error)`, `runningJobsErr() ([]runningJob, error)`, `mergedSinceErr(ts float64) ([]Item, error)`. Each returns the `Query`/`Exec`/`Scan` error instead of `check`; `itemsErr` and `tasksErr` (and the previously-checking `agentSessionsErr`/`runningJobsErr`) now return `rows.Err()` after the loop. In-store calls updated: `itemsWithStatusErr` → `itemsErr`, `mergedSinceErr` → `itemsErr`.
- `internal/factory/cmd_must.go`: added exiting wrappers with the old names/signatures — `items`, `itemsWithStatus`, `tasks`, `agentSessions`, `addRunningJob`, `runningJobs`, `mergedSince` — each delegating to its Err form via `check`, matching T1's wrapper style.
- `internal/factory/store_err_test.go`: added `TestStoreListsReturnErrors`.
## Tests
- `TestStoreListsReturnErrors` in `internal/factory/store_err_test.go`: opens a store, closes the db, then asserts `itemsWithStatusErr(inFlight)`, `tasksErr(Item{ID: 1})`, `agentSessionsErr()`, `runningJobsErr()` and `mergedSinceErr(0)` each return a non-nil error instead of exiting (the test process being alive to assert it proves no exit/panic).
- `factory test internal/factory/store_err_test.go`: PASS (failed first with a build error before the Err forms existed, as expected).
- `factory gate --item 68 --task 2`: PASS on format, lint, test, build. Existing callers outside store.go and existing tests compile unchanged.
## Follow-ups
- `itemsErr` gained a `rows.Err()` check that old `items` lacked (packet-directed); a mid-iteration driver error now surfaces instead of silently truncating. Callers that ignore the error behave as before.
- `refreshItemStatus` and `markRerun` still call the exiting `s.tasks` wrapper from store.go (packet says don't touch them; they convert to Err forms in the next item), so the cmd_must.go "commands only" rule is not yet fully true inside the package.
- `addRunningJobErr` is not exercised by the closed-db test (packet's test list omits it); covered indirectly by wrapper compilation and existing runner tests.
