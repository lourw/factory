## Repro
1. Start `factory run --slots 2` with two features in flight.
2. One job hits an error path that calls `die` (e.g. `r.reload` → `s.item` on a missing row, `s.task` on a missing task, or `s.exec` on a busy/locked db).

## Expected
Only that job fails: the run logs `<tag> <label>: job crashed: <msg>`, keeps the other slot's agent running, and retries the item on a later loop iteration. If the main loop itself hits `die`, the run kills its agents and runs its cleanup before exiting 1.

## Actual
`die` (`internal/factory/store.go:98-101`) calls `os.Exit(1)` from the job goroutine. The whole process exits at once: deferred `releaseRunLock`, `live.Stop` and `teardownIntegration` in `cmdRun` never run, `killAll` is never called, and the other slot's agent (started with `Setpgid`) is orphaned and keeps editing its worktree.

## Suspected area
- `internal/factory/store.go:98-107`: `die`/`check` call `os.Exit`
- `internal/factory/run.go:389-393`: job goroutine `go func(){ defer func(){ r.done <- id }(); fn() }()` with no recover
- `internal/factory/run.go:129-216`: `cmdRun` defers that `os.Exit` skips
- `internal/factory/main.go:204-240`: `Main` dispatch (needs to turn a die panic back into stderr + exit 1)

## Acceptance criteria
- **AC1**: a regression test reproduces the bug and passes after the fix
- **AC2**: an item whose job crashes twice in one run is not relaunched for the rest of that run (no hot crash loop)
- **AC3**: a die outside a job still prints `factory: <msg>` to stderr and exits 1; inside `factory run`'s main goroutine it first kills running agents and lets cmdRun's defers run

## Out of scope
- Retrying agents that die without a return block (item 043, which builds on this).
- Replacing `die`/`check` with returned errors.
- Changing `cmd_gate.go`'s own `os.Exit(1)` calls (normal gate-fail exits).

## Assumptions
- `die` always panics with a sentinel `dieError`; `Main` recovers it and exits 1. No goroutine other than run jobs exists (checked: `run.go:390` is the only `go` statement), so nothing else needs a recover.
- Job goroutines recover any panic, not only `dieError`, so a real bug in one job can't orphan other agents; non-die panics log `fmt.Sprint(p)`.
- A crashed item is retried once (next loop iteration); after 2 crashes in a run it is skipped until the next run.
