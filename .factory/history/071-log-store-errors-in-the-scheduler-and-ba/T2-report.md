Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/scheduler.go`: `inFlightCount` uses `itemsWithStatusErr`; on error `storeErr(Item{}, "list in-flight", err)` and return `r.slots` (treat as full). `activate` uses `itemsWithStatusErr`; on error `storeErr(Item{}, "list ready", err)` + return. `freeSlot() (int, error)`. `startFeature`: freeSlot error handled; `needsYouErr`, `execErr` (save slot) and `setStatusErr` route through `storeErr(it, ...)` + return false. `launch`: `itemsWithStatusErr` error → `storeErr` + return; per-item `nextAction`/`apply` errors → `storeErr(it, ...)` + skip; `r.storeOK()` when the whole pass was clean. Moved `nextAction`/`staleGate`/`missingPackets` to decision.go (see follow-ups).
- `internal/factory/decision.go`: `apply(it, d) (*action, error)` — `execErr`, `setStatusErr`, `checkTaskErr`, `needsYouErr` return their errors to launch (which logs via `storeErr`). Now also holds `missingPackets`, `nextAction` `(decision, error)` (uses `tasksErr`; `rerunFrom`/`getDoc` still swallow) and `staleGate` `(decision, error)` (uses `checkTaskErr`).
- `internal/factory/runner.go`: `readyPlanned` uses `itemsWithStatusErr` + `storeErr(Item{}, "list backlog", err)` — required, it is called first in `activate` and its die-wrapper panicked on a closed DB (AC1); `dryRun` call site updated minimally (ignores error, prints "-").
- `internal/factory/recover.go`: `freeSlot` caller — `storeErr(it, "find free slot", err)` + continue.
- Test call sites updated for the new signatures: `run_test.go`, `next_action_test.go`, `groom_test.go` (assertions unchanged).
## Tests
- `TestSchedulerBacksOffOnClosedDB` in `internal/factory/run_store_err_test.go`: with a closed db and one ready item, `activate()` and `launch()` return without exiting, the run log contains `store error`, `backingOff()` is true and nothing is running (AC1). Failed first with a dieError panic, passes now.
- `TestStoreErrBacksOffAndStops` (T1) still passes; full gate (test + build + format + lint) passes.
## Follow-ups
- Packet assumed ~80 changed lines stay in scheduler.go, but layout_test.go caps the seven runner files at 400 lines and scheduler.go was already 377; error handling forced moving the pure decision functions (`nextAction`, `staleGate`, `missingPackets`) to decision.go, where decision.go's own comment says they belong.
- `readyPlanned` (runner.go) was not in the Do list but is a die-wrapper call on `activate`'s path; guarded it as the minimum for AC1. T3 should cover the remaining die-wrappers on scheduler paths (`groomCandidate`, `retroCandidate`, `dryRun`'s store calls, `reload`).
- `storeErr` "what" tags ("list in-flight", "find free slot", "save slot", "mark building", "needs you", "decide", "apply", "list backlog") were my choice; only "list ready" was dictated.
- `storeOK()` is called only by `launch` after a fully clean pass (per packet); activate/startFeature passes do not reset the count.
