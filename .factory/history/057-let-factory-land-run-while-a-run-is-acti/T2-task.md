## Goal
While a run holds the lock, `factory land` queues a land request and waits; the runner's main loop serves it when no merge job is running, by syncing factory onto main and calling `landFactory`. The runner never pushes.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:209-299`: `runLoop`, the scheduling loop (extracted from `cmdRun` by the reload feature; ticker setup at 241-246, the `for` loop at 247-289; a new installed-version reload check sits inside the `if !r.stopping.Load()` block)
- `internal/factory/run.go:431-438`: `mergeRunning`
- `internal/factory/run.go` (`syncFactory`, line 1204): rebases factory onto main in `r.factoryWT`; returns false if it couldn't
- `internal/factory/git.go:310-396`: `landFactory` (310, the landing function from item 051) and `cmdLand` (380-396, the CLI wrapper)
- `internal/factory/land_request.go`: `requestLand`, `serveLandRequest`, `waitLand`, `errRunEnded`
- `internal/factory/run_summary_test.go:12-20`: building a runner in tests (`newRunner(newTestStore(t), 1)`)

## Do
1. In run.go add:
   ```go
   // maybeServeLand lands factory for a waiting `factory land` when no merge is running.
   // Main goroutine only, so no merge can start while it runs. Never pushes.
   func (r *runner) maybeServeLand() bool {
       if r.mergeRunning() { return false }
       return serveLandRequest(r.s, func(logf func(string, ...any)) error {
           both := func(f string, a ...any) { r.log("land: "+f, a...); logf(f, a...) }
           both("serving a land request")
           if !r.syncFactory(Item{}) { return errors.New("factory couldn't be rebased onto main; see the run log") }
           return landFactory(r.s, both)
       })
   }
   ```
2. In `runLoop` (run.go): always create a 1s ticker — move `t := time.NewTicker(time.Second)` / `defer t.Stop()` / `tick = t.C` (lines 243-245) out of the `if r.live != nil` block (241-246; `refresh` already no-ops without a live block). At the top of each `for {` loop iteration (line 247, before the `if !r.stopping.Load()` block at 248), call `r.maybeServeLand()`.
3. In `cmdLand` (git.go:380-396), declare `landed := false` and replace the active-run `die` (382-384) with:
   ```go
   if pid := activeRun(s.root); pid != 0 {
       fmt.Printf("a factory run is active (pid %d); queued the land, waiting for it to finish its current merge (up to 30m)\n", pid)
       msg, err := waitLand(s, requestLand(s), 30*time.Minute, time.Second, func() bool { return activeRun(s.root) != 0 })
       switch {
       case errors.Is(err, errRunEnded):
           fmt.Println("the run ended; landing directly")
       case err != nil:
           die("land via the active run failed: %v", err)
       default:
           fmt.Println(msg)
           landed = true
       }
   }
   ```
   and only call `landFactory` directly (385-387) when `!landed`. The existing `--push` block (388-395) runs afterwards in this process in both cases.
4. Add the `errors` import where needed: neither run.go nor git.go currently imports it.

## Verify
- Add `TestMaybeServeLandSkipsWhileMerging` in `internal/factory/land_request_test.go`: `r := newRunner(newTestStore(t), 1)`; `requestLand(r.s)`; set `r.running[1] = "merge"`; assert `r.maybeServeLand()` is false and `r.s.meta("land_request") != ""`. (Don't test the serving path here: it needs a real factory worktree.)
- `factory test internal/factory/land_request_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~45 changed lines across run.go and git.go plus ~12 test lines. If it's much bigger, stop and report.
- Never call `git push` from run.go.
- Don't touch: `landFactory`'s body, `syncFactory`, `mergeJob`, the reload logic in `runLoop` (249-262).

## Out of scope
- Showing pending land requests on the board.
- Landing when factory conflicts with main (separate item).
