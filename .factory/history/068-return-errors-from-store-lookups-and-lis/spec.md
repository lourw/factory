## Problem
Store methods exit the process on any error: `exec` calls `check` (store.go ~270-274), `item` calls `die` on an unknown ref (~341-353), `taskN`/`task` die on bad refs (~515-531), `setStatus` dies on a bad status (~460-473), and every list query `check`s its rows. That is fine for a one-shot command but wrong for library code: a busy database inside `factory run` kills the whole run and every agent job with it. This is the first slice of moving `die`/`check` to the command layer: the store gets error-returning methods, and the exiting forms survive only as thin wrappers in a new `cmd_must.go`, so commands and tests keep working unchanged.

## Acceptance criteria
- **AC1**: `itemErr`, `taskErr`, `taskNErr` and `setStatusErr` return errors instead of exiting, with the same messages as today: `no item '999'`, `no task T9 in 001`, `bad task ref 'x' (use T3 or 3)`, `bad status 'bogus' (one of: ...)`
- **AC2**: list queries (`itemsErr`, `itemsWithStatusErr`, `tasksErr`, `agentSessionsErr`, `runningJobsErr`, `addRunningJobErr`, `mergedSinceErr`) return an error when the database is closed instead of exiting
- **AC3**: `die`, `check`, `git` and the exiting wrappers (`exec`, `item`, `task`, `taskN`, `setStatus`, `event`, `items`, `itemsWithStatus`, `tasks`, `agentSessions`, `runningJobs`, `addRunningJob`, `mergedSince`) are defined in `internal/factory/cmd_must.go`, not store.go; existing callers and tests compile unchanged

## Out of scope
- Converting callers outside store.go (later items: git layer, runner).
- Write helpers (`setMeta`, `putDoc`, ...) and `openStore` (next item).

## Assumptions
- Naming: the error-returning form is the old name plus `Err`; the old name stays as the exiting wrapper in cmd_must.go so nothing else changes in this item. Later items move library callers onto the `Err` forms, and a final item enforces that only cmd_*.go and main.go exit.
- Requires 046 (and the numbered-migrations and crash-recovery items, if queued) merged first: they edit store.go and `die`. If `die` by then panics instead of exiting (crash-recovery item), move it as-is.
