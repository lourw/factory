## Goal
Stop `die` from calling `os.Exit` directly: it panics with a sentinel type that `Main` turns back into "stderr + exit 1", and run job goroutines recover it and log the crash instead of killing the run. Start with the regression test.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:98-107`: `die` and `check`
- `internal/factory/main.go:203-240`: `Main`, where the command runs (`c.fn(...)` at the end)
- `internal/factory/run.go:358-400`: `launch`, the job goroutine at lines 389-393
- `internal/factory/run.go:91-108`: `runner.log` and `tag`
- `internal/factory/groom_test.go:47-62`: how a test gives a runner a temp `logFile` and reads it back
- `internal/factory/factory_test.go:422-431`: `newTestStore`, `addItem`

## Do
1. Write the failing test first: new file `internal/factory/jobcrash_test.go`, test `TestRunJobCrashDoesNotExit`:
   - `s := newTestStore(t)`, `it := addItem(s, "Crashy")`, `r := newRunner(s, 2)`, temp `r.logFile` as in groom_test.go.
   - Call `r.runJob(it, "build T1", func() { r.s.item("999") })` synchronously (not with `go`).
   - Assert `<-r.done` yields `it.ID` (use a `select` with a 1s `time.After` fallback that fails).
   - Close the log, read it, assert it contains `tag(it) + " build T1: job crashed: no item '999'"`.
   - Before the fix this test kills the test binary (os.Exit), which is the bug.
2. In `store.go`, add above `die`:
   ```go
   // dieError is what die panics with; Main and run jobs recover it.
   type dieError struct{ msg string }
   ```
   Change `die` to `panic(dieError{fmt.Sprintf(format, a...)})` (no print, no exit). Leave `check` as is.
3. In `main.go`, add `func handleDie()`: `p := recover(); if p == nil { return }; if d, ok := p.(dieError); ok { fmt.Fprintln(os.Stderr, errLine(d.msg)); os.Exit(1) }; panic(p)`. Add `defer handleDie()` as the first line of `Main`.
4. In `run.go`, add method `func (r *runner) runJob(it Item, label string, fn func())`:
   - `defer func() { r.done <- it.ID }()` first, then a second deferred func that does `if p := recover(); p != nil { msg := fmt.Sprint(p); if d, ok := p.(dieError); ok { msg = d.msg }; r.log("%s %s: job crashed: %s", tag(it), label, msg) }`.
   - Then `fn()`.
   - Order matters: the recover defer must run before the `done` send, so declare the `done` defer first.
5. In `launch`, replace lines 389-393 (`id, fn := a.it.ID, a.fn` + the goroutine) with `go r.runJob(a.it, a.label, a.fn)`.

## Verify
- `TestRunJobCrashDoesNotExit` in `internal/factory/jobcrash_test.go` passes.
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~60 changed lines across 4 files. If it's much bigger, stop and report.
- `die`'s user-visible output (`factory: <msg>` via `errLine`, exit 1) must not change for normal commands.
- Don't touch: `nextAction`, `buildJob`, `verifyJob`, `judgeJob`, park sites (other queued items rewrite them).

## Out of scope
- Crash-retry limit (T2) and cmdRun's main-goroutine cleanup (T3).
