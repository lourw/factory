Verdict: PASS

## AC check
- AC2: ✅ run.go:240-258 check sits at top of each pass inside `if !r.stopping.Load()`, before activate/launch, no timer; on change (installedVersion, run.go:97-115, via fileVersion→buildinfo.ReadFile, never executed; +dirty compares mtime) sets reloadTo, stopping, logs `factory <old> → <new> installed; reloading once N running job(s) finish`, skips launch. Drain waits on done (never kills; killAll only on 2nd signal), runLoop defers (lf.Close, releaseRunLock, live.Stop, teardownIntegration, signal.Stop, ticker) run before return, summary skipped (run.go:287-291), cmdRun re-execs `syscall.Exec(exePath, os.Args, os.Environ())` (run.go:296-303). Killed → normal summary, no reload. Tests: TestInstalledVersion (3 packet cases), TestStatusLines reload head (also proves precedence over stopping head, since stopping is already true).
- AC3: ✅ `reload` key registered (store.go:235); off-path logs once via reloadOffLogged and continues (run.go:244-248); clean same-version reinstall never triggers (suffix guard, run.go:110). No automated test for either clause — packet's Verify scoped tests to the two added, so compliant by packet.

## Findings
- [nit] `internal/factory/version_test.go:55-58`: same-version case sets `exeMod` equal to the file's current mtime, so it passes with or without the `strings.HasSuffix(v, "+dirty")` guard in run.go:110; if the test binary is +dirty this case exercises the mtime path, not the clean-version path AC3 cares about. Fix: also assert false when `exeMod` is deliberately offset (e.g. minus one hour) with a non-dirty version, or gate on `!strings.HasSuffix(cur, "+dirty")`.
- [nit] `internal/factory/run.go:287`: after a kill during reload drain, `reloadTo` stays set so the live head still reads `reloading into <v>: waiting for N job(s)` while jobs are being killed. Cosmetic, kill drain is near-instant.

Gate: PASS (format, lint, test, build); focused runs of version_test.go and run_status_test.go PASS. Diff matches packet scope (~80 lines, no leftover debug code, signal semantics untouched; stopOnDie is recover-only so it is a no-op before exec).
