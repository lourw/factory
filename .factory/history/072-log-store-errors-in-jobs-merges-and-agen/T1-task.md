## Goal
Every job in jobs.go handles store errors with `storeErr` and returns.

## Read first (only these; use the line ranges)
- `internal/factory/jobs.go:11-309` (jobs.go: `refreshJob`, `planJob`, `groomJob`, `retroJob`, `buildJob`, `changedDuring`, `verifyJob`, `failRound`, `block`, `rescopeJob`, `judgeJob`; run.go was split by ceb17f0 — the jobs now live in jobs.go, `blockAndPark` is now `block` at jobs.go:231)
- `internal/factory/runner.go:162` (`reload`): uses the exiting `item`
- `internal/factory/runner.go:113-128` (`storeErr`) and `internal/factory/store.go` (`itemErr`, `tasksErr`, `taskErr`, `execErr`, `eventErr`, `setStatusErr`, `putDocErr`, `refreshItemStatusErr`, `needsYouErr`)

## Do
1. runner.go: add `func (r *runner) reloadErr(it Item) (Item, error) { return r.s.itemErr(strconv.Itoa(it.ID)) }` right after `reload` (T2 replaces `reload` with it).
2. In jobs.go replace each exiting call with its Err form: `reload` → `reloadErr`, `tasks` → `tasksErr`, `task` → `taskErr`, `exec` → `execErr`, `event` → `eventErr`, `setStatus` → `setStatusErr`, `putDoc` → `putDocErr`, `refreshItemStatus` → `refreshItemStatusErr`, `needsYou` (park-like) → `needsYouErr`. After each: `if r.storeErr(it, "<job label>", err) { return }`.
3. `changedDuring` returns true (discard the result) when `taskErr` fails, after `storeErr`.
4. `failRound`/`block` return early on the first error.
5. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestJobsLogStoreErrors` in `internal/factory/run_store_err_test.go`: runner with temp logFile; item with T1 `built`; `s.db.Close()`; `r.failRound(it, Task{ItemID: it.ID, N: 1}, "boom", true)` returns; log contains `store error`. Follow `TestRecoverAndSummaryLogStoreErrors` in the same file for the temp-logFile + closed-db setup.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~80 changed lines in jobs.go and runner.go plus the test.
- Don't touch: merge.go, agent.go, integration.go (T2).
