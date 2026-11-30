Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `(r *runner) stopOnDie()` right after `killAll` — on a recovered panic it calls `r.killAll()` (SIGKILLs every registered agent process group) and re-panics so the remaining defers and `Main`'s `handleDie` still run; `cmdRun` now does `defer r.stopOnDie()` on the line after `r := newRunner(...)` (covers every later `die`, incl. the ones before the lock/log setup; dry-run and detach early returns unaffected since the defer only acts on a panic).
- `internal/factory/main.go`: added `io` import and test seams `var dieOut io.Writer = os.Stderr` / `var exitFn = os.Exit`; `handleDie` writes `errLine(d.msg)` to `dieOut` and calls `exitFn(1)`, with an explicit `return` after `exitFn(1)` — required because the stub returns where `os.Exit` did not, and without it `handleDie` fell through to `panic(p)` (this is what the first test run caught).
- `internal/factory/jobcrash_test.go`: added `TestHandleDiePrintsAndExits` and `TestStopOnDieKillsAgents`; imports `bytes`, `os/exec`, `syscall`.
## Tests
- `TestHandleDiePrintsAndExits` in `internal/factory/jobcrash_test.go`: proves a die outside a job still prints exactly `factory: boom 1\n` (unstyled, via `setStyledErr(t, false)`) and exits with code 1.
- `TestStopOnDieKillsAgents` in `internal/factory/jobcrash_test.go`: proves `stopOnDie` kills a registered agent (`sleep 30`, own process group) — `cmd.Wait()` returns an error within 2s — and re-panics with the original `dieError`.
- `factory test internal/factory/jobcrash_test.go` passes (all 4 tests in the package compile and run).
## Follow-ups
- Out of scope per packet, not done: SIGTERM-first graceful agent shutdown; changes to the detach path.
- Packet didn't dictate: the `return` after `exitFn(1)` in `handleDie` (see Changed) — needed for the seam to be test-safe; real behavior unchanged since `os.Exit` never returns.
- AC3's "first kills running agents and lets cmdRun's defers run" is satisfied as the packet's Do prescribes placement: `stopOnDie` is deferred first, so during unwind the other cmdRun defers (teardown, live.Stop, releaseRunLock, log close) run before `killAll`; the observable contract (agents not orphaned, defers run, `factory: <msg>` + exit 1) holds.
- CLI quirk (pre-existing, from T2 note): `factory test internal/factory` resolves to `./internal` and reports `[setup failed]`; used the test-file path instead.
