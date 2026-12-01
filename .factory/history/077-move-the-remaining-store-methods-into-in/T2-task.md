## Goal
Move gate-run recording and gate-table lookups into internal/store with error results, and make `runGate`/`runSetup` return a store error instead of exiting, so the runner logs it via `storeErr` (AC1: gate-run rows incl. the cache lookup go through internal/store).

## Read first (only these; use the line ranges)
- `internal/factory/cmd_gate.go:130-143`: `recordRun` (uses the exiting `s.exec`!) and `cachedPass` — the code to move.
- `internal/factory/cmd_gate.go:52-74` (`envForErr`, its `env:%` query moves), `:157-216` (`runGate`, `runSetup`), `:246-258` (cmdGate), `:268-296` (cmdTest: `test_focused` query + `recordRun`), `:308-315` (gateConfig's `SELECT cmd FROM gate WHERE name=?`).
- `internal/factory/cmd_human.go:42-53`: latest `gate_runs` ok/ts per name.
- `internal/factory/cmd_must.go:211-214` (`envFor` wrapper over `envForErr`).
- Callers to update: `git.go:404-411` (landFactory, returns error), `scheduler.go:107`, `jobs.go:188`, `merge.go:139` (runner side — use `storeErr`, pattern at `runner.go:113-125`).
- `internal/factory/gate_cache_test.go:31-45` (runGate test style), `internal/factory/store_err_test.go:30-48` (closed-db style).

## Do
- Create `internal/store/gate.go` (package store), SQL byte-identical:
  - `RecordGateRun(itemID, n int, name string, ok bool, secs float64, log, tree string) error` (ok→int as today).
  - `GateCachePass(name, key string) (bool, error)` — returns whether the latest matching run passed; no row → (false, nil).
  - `GateCmd(name string) (string, error)` — `SELECT cmd FROM gate WHERE name=?`; no row → sql.ErrNoRows.
  - `GateEnv() ([][2]string, error)` — the `name LIKE 'env:%'` query from `envForErr` (raw names; prefix-trim stays in factory).
  - `LastGateRun(name string) (ok bool, ts float64, err error)` — the cmd_human query; no row → zero values, nil error.
- `cmd_gate.go`: `envForErr` uses `GateEnv` and propagates errors (keep the "read everything first" comment's intent). `runGate`/`runSetup` become `(bool, string, error)`: propagate errors from `GateCmd`, `GateCachePass`, `RecordGateRun`, `envForErr` (return `false, "", err`); behavior when err==nil unchanged, incl. "PASS (cached)" and "no checks configured" strings. `runSetup` treats no-setup-row as `(true, "", nil)`.
- `gateList`/`gateRows` stay untouched (T3 moves them).
- Callers: cmdGate (`cmd_gate.go:254`) and cmdTest — on err `die("%v", err)`; `git.go` landFactory — return the error; scheduler/jobs/merge runner sites — `if _, summary, err := ...; r.storeErr(it, "gate", err) { return }` then existing `!ok` handling on summary. `gateStatus` in cmd_human.go: call `LastGateRun`, keep skip-on-error behavior (a store error there just skips the name as today).

## Verify
- Add `TestRunGateClosedDB` in `internal/factory/gate_cache_test.go`: `s := newTestStore(t)`; configure a gate check via the existing pattern in that file; `s.db.Close()`; assert `runGate` returns err != nil and `runSetup` returns err != nil.
- Add `TestGateStoreErrors` in `internal/factory/store_err_test.go`: on closed db `recordRun`'s new path (`s.Store.RecordGateRun`), `GateCachePass`, `GateCmd`, `GateEnv`, `LastGateRun` return non-nil errors.
- `factory test internal/factory/gate_cache_test.go` then the full gate; `TestGateCache` behavior (cached PASS lines, run counts) must stay green unchanged.

## Constraints
- Expected size: ~160 changed lines across ~9 files (mostly signature threading). Much bigger → stop and report.
- Plain stdout of `factory gate`, `factory test`, stats and run logs must stay byte-identical on success paths.
- Don't touch: stale.go, cmd_doc.go, history*.go, cmd_pm.go, cmd_task.go, the cmdStats/printAgentStats queries (lines 373-500; T5's job).

## Out of scope
- Moving `gateRows`/`gateRow` (T3). Removing cmd_must.go wrappers. Changing `runCheck`'s process handling.
