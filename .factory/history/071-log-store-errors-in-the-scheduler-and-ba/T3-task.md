## Goal
Recovery, the summary, the dry run and backlog selection log store errors instead of exiting.

## Read first (only these; use the line ranges)
- `internal/factory/recover.go` (`recover`, `summary`): `clearRunningJobs`, `agentSessions`, `itemsWithStatus`, `exec`, `setStatus`, `reload` calls
- `internal/factory/scheduler.go` (`dryRun`, `groomCandidate`) or runner.go if they moved there
- `internal/factory/cmd_run.go` (`cmdRun`): `setMeta`, `mainBranch`, `ensureIntegration`, `acquireRunLock` calls (cmd file: may keep the exiting wrappers; leave them)

## Do
1. `recover()`: use `clearRunningJobsErr`, `agentSessionsErr`, `itemsWithStatusErr`, `execErr`, `setStatusErr`, `itemErr` (instead of `r.reload`); on error `storeErr(it, "recover", err)` and `continue` with the next item (return if the list query itself failed).
2. `summary()`: each `itemsWithStatusErr` error → `r.log("summary: %v", err)` and skip that section (don't call storeErr: the run is ending).
3. `dryRun()`: on a store error print `error: <err>` for that item and continue (it's a command-like path but lives in library code).
4. `groomCandidate()`: `itemsWithStatusErr` error → `storeErr`, return `Item{}, false`.
5. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestRecoverAndSummaryLogStoreErrors` in `internal/factory/run_store_err_test.go`: runner with temp logFile, `s.db.Close()`, `r.recover()` and `r.summary()` return; log contains `store error (recover` and `summary:`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~60 changed lines in recover.go, scheduler.go/runner.go and the test.
- Don't touch: jobs.go, merge.go, agent.go, integration.go (next item).
