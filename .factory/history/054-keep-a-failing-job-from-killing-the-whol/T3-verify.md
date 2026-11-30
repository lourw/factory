Verdict: PASS

## AC check
- AC3: ✅ TestHandleDiePrintsAndExits asserts exact "factory: boom 1\n" on the dieOut seam and exit code 1 (production defaults remain os.Stderr/os.Exit, main.go:207-208). TestStopOnDieKillsAgents starts `sleep 30` in its own pgroup, registers it in r.procs, dies under `defer r.stopOnDie()`, and fails via 2s-timeout if the group isn't SIGKILLed or if the dieError isn't re-panicked. stopOnDie (run.go:788-793) is a no-op on normal returns, so the dry-run/detach early paths are unaffected; the re-panic reaches Main's handleDie (main.go:227). Gate (format/lint/test/build) PASSes on this tree.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:139`: defer-ordering nuance — stopOnDie registers before lf.Close/releaseRunLock/live.Stop/teardownIntegration, so LIFO runs killAll after those defers, not literally "first". Functionally fine (none of those defers spawn or wait on agents; killAll still runs before exit) and exactly the placement the packet prescribed; flag only against the AC's wording.
- [nit] Tooling observation (not this commit): `factory test <pattern>` passes vacuously (nonexistent test names also PASS) and `factory test internal/factory` fails with "./internal [setup failed]", so focused runs gave no signal; verification relied on the gate's PASS plus code reading.

Scope: +78 lines across the 3 packet files (slightly over the ~55 estimate, test-dominated); no changes to the cmdRun main loop, job functions, or the detach path. No leftover debug code; test seams restored via t.Cleanup; locks consistent with killAll's r.mu.
