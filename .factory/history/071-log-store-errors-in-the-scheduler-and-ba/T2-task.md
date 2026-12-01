## Goal
Every store call in scheduler.go goes through an `Err` form; errors go to `storeErr` and the function returns early.

## Read first (only these; use the line ranges)
- `internal/factory/scheduler.go` (`inFlightCount`, `activate`, `freeSlot`, `startFeature`, `launch`, `nextAction`, `apply`, `staleGate`): every `r.s.<method>(` call
- `internal/factory/cmd_must.go`: list of wrapper names (each has an `<name>Err` form)

## Do
1. `inFlightCount() int`: on `itemsWithStatusErr` error call `storeErr` and return `r.slots` (treat as full).
2. `activate()`: `itemsWithStatusErr` error → `storeErr(Item{}, "list ready", err)`; return.
3. `freeSlot() (int, error)`; callers handle the error.
4. `startFeature`: `execErr`, `setStatusErr` and the park-like call's `Err` form → `storeErr(it, ..., err)`; return false.
5. `nextAction(it Item) (decision, error)` (uses `tasksErr`, `checkTaskErr`; `rerunFrom`/`getDoc` already swallow errors) and `apply(it, d) (*action, error)` (uses `execErr`, `setStatusErr`, `checkTaskErr`, the park-like `Err` form); `staleGate(it, t) (decision, error)`.
6. `launch()`: `itemsWithStatusErr` error → `storeErr`, return; per item, a `nextAction`/`apply` error → `storeErr(it, ...)` and skip the item; when the whole pass had no error call `r.storeOK()`.
7. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestSchedulerBacksOffOnClosedDB` in `internal/factory/run_store_err_test.go`: store with one `ready` item, `r := newRunner(s, 2)` with temp logFile, `s.db.Close()`, call `r.activate()` and `r.launch()` → both return, log contains `store error`, `r.backingOff()` true, `len(r.running) == 0`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~80 changed lines in scheduler.go plus the test. Log strings for the non-error paths unchanged.
- Don't touch: dryRun and groomCandidate beyond compiling (T3), jobs.go, merge.go.
