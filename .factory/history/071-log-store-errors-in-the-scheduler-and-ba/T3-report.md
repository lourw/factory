Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/recover.go`: `recover()` now uses `clearRunningJobsErr`, `agentSessionsErr`, `itemsWithStatusErr`, `execErr`, `itemErr` (instead of `r.reload`) and `setStatusErr`; each error routes through `storeErr(it, "recover", err)` — the pre-loop and list-query failures return, per-item failures `continue` to the next item. `summary()` uses `itemsWithStatusErr` at all four call sites; each error logs `summary: %v` and skips that section (no `storeErr`, the run is ending).
- `internal/factory/runner.go`: `dryRun()` uses `itemsWithStatusErr` for the in-flight and ready lists (prints `error: <err>` and continues) and now prints `error: <err>` per item when `nextAction` fails instead of silently printing "-". `groomCandidate()` uses `itemsWithStatusErr`; on error `storeErr(Item{}, "list backlog", err)` and return `Item{}, false`.
- `internal/factory/run_store_err_test.go`: added `TestRecoverAndSummaryLogStoreErrors`.
## Tests
- `TestRecoverAndSummaryLogStoreErrors` in `internal/factory/run_store_err_test.go`: with the database closed, `r.recover()` and `r.summary()` return instead of exiting (previously panicked through the `die` wrapper) and the log contains `store error (recover` and `summary:`.
## Follow-ups
- In `recover()`, a `clearRunningJobsErr` or `agentSessionsErr` failure returns early rather than continuing into the item loop (the packet only dictated `continue` for per-item errors); with those failing the DB is almost certainly unusable anyway.
- `groomCandidate`'s storeErr "what" string is `"list backlog"` (packet didn't specify), matching `readyPlanned`.
- `cmdRun`'s exiting wrappers (`setMeta`, `acquireRunLock`, etc.) left alone per packet.
