Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/runner.go`: added `func (r *runner) reloadErr(it Item) (Item, error)` right after `reload` (T2 replaces `reload` with it).
- `internal/factory/jobs.go`: every store call now uses its Err form with `if r.storeErr(it, "<label>", err) { return }` after it — `reload`→`reloadErr`, `tasks`→`tasksErr`, `task`→`taskErr`, `exec`→`execErr`, `event`→`eventErr`, `setStatus`→`setStatusErr`, `putDoc`→`putDocErr`, `refreshItemStatus`→`refreshItemStatusErr`, `needsYou`→`needsYouErr`, in refreshJob, planJob, groomJob, retroJob, buildJob, verifyJob, rescopeJob, judgeJob. `changedDuring` returns true (discards the result) after `storeErr` when `taskErr` fails. `failRound` and `block` return early on the first error. No exiting store calls remain in jobs.go.
## Tests
- `TestJobsLogStoreErrors` in `internal/factory/run_store_err_test.go`: runner with temp logFile, item with T1 built, `s.db.Close()`; `r.failRound(it, Task{ItemID: it.ID, N: 1}, "boom", true)` and `r.block(...)` return without panicking/exiting and the run log contains `store error`. Red first (panic: factory.dieError from jobs.go failRound), green after; `factory test internal/factory/run_store_err_test.go` PASS, `factory gate --item 72 --task 1` PASS.
## Follow-ups
- `TestRunnerFilesStaySmall` caps jobs.go at 400 lines (was 309), so two compressions beyond the packet's literal mapping were needed (final: 397): (1) reload/task sites use direct `it, err := r.reloadErr(it)` instead of a temp + `it = it2`; on reload failure `it` is zero, so that single error line logs untagged via storeErr's ID==0 branch; (2) judgeJob's three identical needsYou arms share one `why` variable + single needsYouErr/log tail (identical reason strings and log output).
- `go`/`gofmt` are not in the builder shell allowlist; format and build were verified through the gate's format/build checks instead of running them directly.
- `factory test internal/factory` (bare dir arg) resolves to `./internal` and fails setup; used the test-file path form, which runs the whole package.
