## Goal
A `die` on `cmdRun`'s own goroutine now panics; make sure it kills every running agent process group before unwinding (so the defers `releaseRunLock`, `live.Stop`, `teardownIntegration` run) and that `Main` still prints the message and exits 1. Add tests for both paths.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:129-184`: `cmdRun` through its defers; `r := newRunner(...)` is at line 137. New since this packet was written: a detach early-return block at 158-161 (`shouldDetach`/`detachRun`); the defers (`lf.Close` 166, `releaseRunLock` 171, `live.Stop` 174, `teardownIntegration` 183) now sit lower than before.
- `internal/factory/run.go:744-752`: `killAll`
- `internal/factory/main.go`: `handleDie` — added by T1, so it exists on this feature branch, not at the factory tip (main.go:204-214 there). It recovers `dieError`, prints `errLine(d.msg)` via `fmt.Fprintln(os.Stderr, ...)` and calls `os.Exit(1)`.
- `internal/factory/run.go:635-655`: how agents start with `Setpgid` (639) and are registered in `r.procs` (654) — unchanged.

## Do
1. In `run.go` add, right after `killAll`:
   ```go
   // stopOnDie kills running agents when cmdRun's goroutine panics (die), then re-panics
   // so cmdRun's other defers and Main's handleDie still run.
   func (r *runner) stopOnDie() {
   	if p := recover(); p != nil {
   		r.killAll()
   		panic(p)
   	}
   }
   ```
2. In `cmdRun`, add `defer r.stopOnDie()` on the line after `r := newRunner(s, a.intFlag("slots", 2))` (run.go:137 at the tip; one line lower on this branch). The new dry-run and detach early returns come later and are fine: the defer only acts on a panic.
3. In `main.go`, make `handleDie` testable: add package vars `var dieOut io.Writer = os.Stderr` and `var exitFn = os.Exit`; use them in `handleDie` instead of `os.Stderr`/`os.Exit`. `io` is not yet imported in main.go — add it.

## Verify
In `internal/factory/jobcrash_test.go` (exists from T2; `time` already imported, add `bytes`, `os/exec`, `syscall` as needed):
- Add test `TestHandleDiePrintsAndExits`: swap `dieOut` for a `bytes.Buffer` and `exitFn` for a func that records the code (restore both with `t.Cleanup`); run `func(){ defer handleDie(); die("boom %d", 1) }()`; assert buffer is `"factory: boom 1\n"` (use the existing `setStyledErr(t, false)` helper from errstyle_test.go:10, which restores after) and code is 1.
- Add test `TestStopOnDieKillsAgents`: `r := newRunner(newTestStore(t), 1)`; start `exec.Command("sleep", "30")` with `SysProcAttr: &syscall.SysProcAttr{Setpgid: true}`, add it to `r.procs`; run `func(){ defer func(){ p := recover(); if _, ok := p.(dieError); !ok { t.Errorf(...) } }(); func(){ defer r.stopOnDie(); die("x") }() }()`; then `cmd.Wait()` must return an error within 2s (process killed), checked via a goroutine + `select` with `time.After`.
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~55 changed lines across 3 files.
- Don't touch: the main loop body in `cmdRun` or the job functions.

## Out of scope
- Graceful (SIGTERM-first) shutdown of agents; `killAll` already SIGKILLs the group.
- The new background/detach path (`shouldDetach`, `detachRun`): no changes there.
