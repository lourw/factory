## Goal
The main loop notices a newly installed factory version, drains, and re-execs into it at a safe point.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:42-87`: `runner` struct (42-70), `newRunner` (79-87; the resolved executable path is computed at 80-83 — keep the full path)
- `internal/factory/run.go:130-231`: `cmdRun`: setup (incl. `defer r.stopOnDie()` at 139 and the detach check at 160-163 — both stay in `cmdRun`), defers (lock, live, integration), main loop with `select`, summary
- `internal/factory/run.go:246-252`: `statusLines` head ("stopping: ...")
- `internal/factory/store.go:215-235`: `configKeys`
- `internal/factory/version.go:44-59`: `selfVersion`, `fileVersion` (T1)

## Do
1. `configKeys["reload"] = "on | off: re-exec factory run into a newly installed version once running jobs finish (default on)"`.
2. Runner fields: `exePath string`, `version string` (selfVersion at start), `exeMod time.Time` (mtime at start, for +dirty builds), `reloadTo string` (the pending new version), `reloadOffLogged bool`. Set them in `newRunner` (79-87).
3. `func (r *runner) installedVersion() (string, bool)`: `v, err := fileVersion(r.exePath)`; on err return "", false. If `v != r.version` → (v, true). If `v == r.version` and strings.HasSuffix(v, "+dirty") and the file's mtime differs from `r.exeMod` → (v+" (rebuilt)", true). Else ("", false).
4. Split `cmdRun`: move everything from the run-log creation (`check(os.MkdirAll(...))` at 164) onward into `func (r *runner) runLoop() (reloadTo string)` so its defers (lf.Close, releaseRunLock, live.Stop, teardownIntegration, signal.Stop, ticker Stop) run before returning; keep `defer r.stopOnDie()` (139), the detach check (160-163) and everything before 164 in `cmdRun`. `cmdRun` then: `if v := r.runLoop(); v != "" { reexec(r.exePath) }` with `var execFn = syscall.Exec` and `reexec` calling `execFn(path, os.Args, os.Environ())`, `die("reload failed: %v", err)` on error. (Re-exec is detach-safe: `runLoop` only runs when `--foreground` is in os.Args or stdout is not a terminal; both survive exec, so `shouldDetach` stays false in the re-exec'd process.)
5. Loop (200-226): no timer. At the top of each pass, inside the existing `if !r.stopping.Load()` block (201-204) and before `r.activate()`/`r.launch()`, when `r.reloadTo == ""` and `installedVersion` reports a change: if `r.s.cfg("reload","on") == "off"`, log `"factory %s → %s installed; reload off"` once (reloadOffLogged); else set `r.reloadTo`, `r.stopping.Store(true)`, log `"factory %s → %s installed; reloading once %d running job(s) finish"`, and skip activate/launch for this pass.
6. When the loop ends with `r.reloadTo != ""` and `!r.killed.Load()`: log `"reloading into %s"`, skip `r.summary()` (230), return reloadTo. A Ctrl-C while draining works as today (second Ctrl-C kills; killed → no reload, normal summary).
7. `statusLines` (246-252): while `r.reloadTo != ""` the head is `reloading into <v>: waiting for N job(s)` (yellow, like stopping; it takes precedence over the stopping head, since reloading also sets `stopping`).

## Verify
- Add `TestInstalledVersion` in `internal/factory/version_test.go`: build a runner literal with `exePath = os.Args[0]`, `version = "other"` → reports `(fileVersion(os.Args[0]), true)`; with `version` equal to the file's version and not dirty → false; with a missing `exePath` → false.
- Add a case to `internal/factory/run_status_test.go` for the `reloading into` head (mirror the stopping case at 40-44).
- `factory gate`.

## Constraints
- ~80 lines. Normal runs' output is unchanged apart from T1's version in the first line. Don't change signal semantics.
