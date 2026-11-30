Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: added `configKeys["reload"]` — "on | off: re-exec factory run into a newly installed version once running jobs finish (default on)".
- `internal/factory/run.go`: runner fields `exePath` (resolved exe path, kept full), `version` (selfVersion at start), `exeMod` (exe mtime at start), `reloadTo`, `reloadOffLogged`; set in `newRunner` (mtime via os.Stat). Added `installedVersion()` (fileVersion vs r.version; +dirty same-version with changed mtime → `v (rebuilt)`). Split `cmdRun`: everything from the run-log creation into `runLoop() (reloadTo string)` so its defers (lf.Close, releaseRunLock, live.Stop, teardownIntegration, signal.Stop, ticker Stop) run before returning; `cmdRun` keeps `defer r.stopOnDie()`, the detach check and flag setup, then `if v := r.runLoop(); v != "" { reexec(r.exePath) }`. `var execFn = syscall.Exec`; `reexec` calls `execFn(path, os.Args, os.Environ())`, `die("reload failed: %v", err)` on error. Loop: at the top of each pass inside `if !r.stopping.Load()`, before activate/launch (no timer), on a detected change: `reload off` → log `factory <old> → <new> installed; reload off` once (reloadOffLogged), keep running; else set reloadTo, `stopping.Store(true)`, log `factory <old> → <new> installed; reloading once N running job(s) finish`, skip activate/launch. Loop end: reloadTo != "" and !killed → log `reloading into <v>`, skip summary, return reloadTo (Ctrl-C drain semantics unchanged: killed → normal summary, no reload). `statusLines`: `reloading into <v>: waiting for N job(s)` head (yellow) takes precedence over the stopping head.
- `internal/factory/version_test.go`: `TestInstalledVersion`.
- `internal/factory/run_status_test.go`: `reloading into` head case (with stopping also set, proving precedence).
## Tests
- `TestInstalledVersion` in `internal/factory/version_test.go`: `exePath = os.Args[0]` with `version = "other"` reports `(fileVersion(os.Args[0]), true)`; version equal to the file's version with `exeMod` = actual mtime → false; missing `exePath` → false. Failed first (undefined fields/method), passes now.
- `TestStatusLines` (extended) in `internal/factory/run_status_test.go`: reloading head renders `reloading into v9.9.9: waiting for 1 job(s)` even while stopping is set.
- `factory gate`: PASS (format, lint, test, build).
## Follow-ups
- `reexec` itself is not unit-tested (it replaces the process image); `execFn` is a var so a test could stub it.
- A clean rebuild of the same revision is indistinguishable via build info, so it never triggers — documented on `installedVersion` (matches AC3).
