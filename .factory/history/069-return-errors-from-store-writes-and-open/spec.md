## Problem
After the lookup/list slice, store.go still exits the process from its write helpers (`setMeta`, `setCfg`, `putDoc`, `recordAgentRun`, the agent-session and running-job bookkeeping), from the item-state helpers (`refreshItemStatus`, `markRerun`, `park`, `normTaskList`), from `openStore`/`migrate`/`hasColumn` and from the project registry. This slice finishes store.go: every function in it returns errors, the exiting forms move to `cmd_must.go`, and a test keeps store.go from exiting again.

## Acceptance criteria
- **AC1**: write helpers return an error when the database is closed instead of exiting: `setMetaErr`, `setCfgErr`, `putDocErr`, `recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `removeRunningJobErr`, `clearRunningJobsErr`, `refreshItemStatusErr`
- **AC2**: `openStoreErr(root, false)` on a directory without a factory db returns the error `no factory db in <root> (run `factory init`)` and no store
- **AC3**: `TestStoreGoDoesNotExit` in `internal/factory/exit_test.go` parses store.go and fails on any call to `die`, `check`, `os.Exit` or to a function declared in `cmd_must.go`; it passes

## Out of scope
- Callers outside store.go (git layer, stale.go, runner: later items).
- `nextFor`'s call to `mainBranch` (git.go; converted with the git layer).

## Assumptions
- Requires the previous store slice (lookups and lists) merged: `execErr`, `eventErr`, `itemErr`, `tasksErr`, `setStatusErr` and `cmd_must.go` exist.
- Item 046 deletes `Store.park` and may add other item-state helpers (e.g. `needsYou`, rescope counters). Convert whichever of these exist in store.go when the task runs; the rule is "no function in store.go exits".
