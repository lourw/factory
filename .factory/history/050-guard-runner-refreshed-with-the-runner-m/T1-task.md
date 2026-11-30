## Goal
All access to `runner.refreshed` goes through two small helpers that hold `r.mu`, so the job goroutine (`refreshJob`) and the main loop (`staleGate`) don't race.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:46-102` (`runner` struct, `newRunner`): the `refreshed` and `held` fields
- `internal/factory/run.go:127-140` (`log`): how `r.mu` is locked
- `internal/factory/run.go:650-671` (`staleGate` tail, `refreshJob`): the two accesses
- `internal/factory/factory_test.go:425-428` (`newTestStore`): test store helper
- `README.md:179`: the "Run the tests with ..." line

## Do
1. Test first: create `internal/factory/refreshed_test.go` with `TestRefreshedConcurrentAccess`:
   - `s := newTestStore(t)`, `r := newRunner(s, 2)`.
   - Start 8 goroutines with a `sync.WaitGroup`. Each loops 200 times: `r.markRefreshed(fmt.Sprintf("%d:%d", g, i))` and `r.wasRefreshed(fmt.Sprintf("%d:%d", (g+1)%8, i))`.
   - After `wg.Wait()`, assert `r.wasRefreshed("3:199")` is true and `r.wasRefreshed("9:0")` is false.
   - It won't compile yet (helpers missing), which is the expected failing state.
2. In `run.go`, right after `refreshJob` (ends line 671), add:
   ```go
   // markRefreshed records that key ("item:task") got a refresh job this run.
   // Job goroutines call it, so it holds r.mu.
   func (r *runner) markRefreshed(key string) { r.mu.Lock(); r.refreshed[key] = true; r.mu.Unlock() }

   // wasRefreshed reports whether key was refreshed this run.
   func (r *runner) wasRefreshed(key string) bool { r.mu.Lock(); defer r.mu.Unlock(); return r.refreshed[key] }
   ```
   (gofmt will expand them to multi-line bodies; that's fine.)
3. In `staleGate` replace `if r.refreshed[key] {` (line 651) with `if r.wasRefreshed(key) {`. Change only that condition; leave the body as is.
4. In `refreshJob` replace `r.refreshed[key] = true` (line 664) with `r.markRefreshed(key)`.
5. Update the struct field comments (run.go 72-73): `refreshed` → `// "item:task" refreshed once this run; guarded by mu (refreshJob writes from a job goroutine)`; `held` → append `(main goroutine only)`.
6. Make sure nothing else reads `r.refreshed` directly: `rg -n 'refreshed\[' internal/factory` should only show the helpers and `newRunner`.
7. README.md line 179: after `go vet ./... && go test ./...`, add a sentence: "The scheduler runs jobs on goroutines, so also run `go test -race ./internal/factory/` after touching runner state."
8. `factory test internal/factory/refreshed_test.go` must pass.

## Verify
- Add test `TestRefreshedConcurrentAccess` in `internal/factory/refreshed_test.go`
- `factory test internal/factory/refreshed_test.go` must pass, then the full gate. (The race detector run is `go test -race ./internal/factory/`; the gate doesn't run it, so the verifier/human does.)

## Constraints
- Expected size: ~45 changed lines across 3 files. If it's much bigger, stop and report.
- Don't touch: gate config, `nextAction`, `buildJob`, `verifyJob`, `judgeJob`, any `park` call or message

## Out of scope
- Locking `held`, `running`, `started`, `runTag` (main goroutine only)
