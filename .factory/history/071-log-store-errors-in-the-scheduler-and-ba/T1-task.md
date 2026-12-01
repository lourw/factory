## Goal
A single runner helper logs store errors, starts a backoff and counts consecutive failures; the main loop respects it.

## Read first (only these; use the line ranges)
- `internal/factory/runner.go:24-63` (`runner` struct): fields; `mu` guards fields touched from job goroutines
- `internal/factory/runner.go:89-102` (`log`)
- `internal/factory/cmd_run.go:139-163` (`runLoop` loop body): the `activate`/`launch` guard, the `len(r.running) == 0` break, the `select` (the sigc case at 154-162)
- `internal/factory/groom_test.go:95-116` (`TestSummaryPlannedAndNeedsYou`): runner with a temp `logFile` to read the log back

## Do
1. runner.go: add fields `backoffUntil time.Time` and `storeErrs int` (guarded by `r.mu`), and constants `storeBackoff = 5 * time.Second`, `maxStoreErrors = 5`.
2. Add:
   ```go
   // storeErr logs a store error and backs the scheduler off; after maxStoreErrors in a row it
   // stops the run. It returns err != nil, so callers write: if r.storeErr(it, "what", err) { return }.
   func (r *runner) storeErr(it Item, what string, err error) bool
   ```
   On a non-nil err: under `r.mu` increment `storeErrs` and set `backoffUntil = time.Now().Add(storeBackoff)`; log `"%s store error (%s): %v; backing off 5s"` with `tag(it)` (or just `"store error (...)"` when `it.ID == 0`); when the count reaches `maxStoreErrors` and not already stopping, `r.stopping.Store(true)` and log `"stopping: %d store errors in a row"`.
3. Add `func (r *runner) backingOff() bool` (under `r.mu`: `time.Now().Before(r.backoffUntil)`) and `func (r *runner) storeOK()` (under `r.mu`: `storeErrs = 0`).
4. cmd_run.go `runLoop`: the guard at 139 wraps `activate`/`launch` — extend it to `if !r.stopping.Load() && !r.backingOff() {`. At the `len(r.running) == 0` break (145-147): if `r.backingOff() && !r.stopping.Load()`, wait with `select { case <-time.After(time.Until(<backoffUntil read under mu>)): case <-sigc: <same handling as the existing sigc case at 154-162> }` and `continue` instead of breaking.

## Verify
- Add `TestStoreErrBacksOffAndStops` in new `internal/factory/run_store_err_test.go`: runner with temp logFile; `r.storeErr(Item{}, "x", nil)` is false; `r.storeErr(Item{}, "x", errors.New("boom"))` is true, `r.backingOff()` true, log contains `store error (x): boom`; four more calls → `r.stopping.Load()` true and log contains `stopping: 5 store errors in a row`; then `r.storeOK()` followed by one more error leaves `r.storeErrs == 1`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~60 changed lines across runner.go, cmd_run.go and the test.
- Don't touch: scheduler.go, jobs.go (T2/T3 and the next item use storeErr).
