Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/gate.go` (new): `RecordGateRun`, `GateCachePass` (no row → false, nil), `GateCmd` (no row → sql.ErrNoRows), `GateEnv` (raw `env:%` names, prefix-trim left to factory), `LastGateRun` (no row → zero values, nil error). SQL byte-identical; uses the package's `now()` and `s.db`.
- `internal/factory/cmd_gate.go`: `envForErr` now reads via `GateEnv` and propagates errors; deleted the exiting `recordRun` (used `s.exec`) and `cachedPass`; `runGate`/`runSetup` are now `(bool, string, error)` and propagate `GateCmd`/`GateCachePass`/`RecordGateRun`/`envForErr` errors as `false, "", err` (runSetup: no setup row → `true, "", nil`); success-path strings incl. "PASS (cached)" and "no checks configured" unchanged. `cmdGate` and `cmdTest` die on the new errors; `cmdTest` and `gateConfig` read their `SELECT cmd FROM gate` via `GateCmd` keeping their existing die messages. `gateList`/`gateRows` untouched.
- `internal/factory/cmd_human.go`: `lastGate` uses `LastGateRun`; store errors and "no run yet" (ts == 0) skip the name, as before.
- `internal/factory/git.go`: `landFactory` returns the runSetup/runGate store error.
- `internal/factory/scheduler.go`, `internal/factory/jobs.go`, `internal/factory/merge.go`: runner sites use `if ... err := ...; r.storeErr(it, "gate", err) { return }` then the existing `!ok` handling on summary.
## Tests
- `TestRunGateClosedDB` in `internal/factory/gate_cache_test.go`: with a configured gate check and a closed db, `runGate` and `runSetup` return non-nil errors instead of exiting.
- `TestGateStoreErrors` in `internal/factory/store_err_test.go`: no-row contracts (GateCachePass false/nil, GateCmd sql.ErrNoRows, LastGateRun zero/nil), a RecordGateRun round-trip, and non-nil errors from all five methods on a closed db.
- `TestGateCache` unchanged in behavior (cached PASS lines, run counts) — call sites adapted to the 3rd return via a small `gateRun` helper that fails the test on err.
## Follow-ups
- runGate hoists the loop-invariant `ctx`/`env` above `gateRows()`: required so it returns a store error before the still-exiting `check()`-based `gateRows` (T3's job) is reached; side effect is one env read + cacheDir mkdir on the "no checks configured" and all-cached paths (no stdout change). T3 can fold this when it moves `gateRows`.
- `cmdTest` keeps `die("no test_focused configured ...")` for any `GateCmd` lookup error (identical to today, incl. real DB errors); only the new `RecordGateRun` error dies as `die("%v", err)`. Same reasoning for `gateConfig`'s "no gate check %s".
- `cmdTest` still uses the exiting `envFor` wrapper (cmd_must.go wrapper removal is out of scope); `gateConfig`'s `DELETE FROM gate` stays (not in the move list).
