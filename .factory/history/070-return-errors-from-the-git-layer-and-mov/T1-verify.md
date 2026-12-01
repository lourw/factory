Verdict: PASS

## AC check
- AC1: ✅ acquireRunLockErr half — TestAcquireRunLockErrActive (runlock_test.go:13) starts a live `sleep 30`, writes its pid to lockPath(root), asserts err.Error() byte-equals `a factory run is already active (pid <pid>)`; if acquireRunLockErr exited instead of returning, the test binary dies → fails. ensureIntegrationErr half — no automated test, but packet's Verify section scoped tests to the runlock case only; code at git.go:219 returns (not exits) fmt.Errorf with byte-identical `the factory branch is checked out in %s; switch away from the factory branch first`.

## Packet items
1. mainBranchErr: die → errors.New with exact message; setMetaErr error returned (git.go:194,199). ✅
2. ensureIntegrationErr: both `git(...)` calls → gitOut(...) with error returns; die → fmt.Errorf exact message; MkdirAll error returned. ✅
3. acquireRunLockErr: exact message; WriteFile error returned directly (git.go:270,273). ✅
4. gc: all three lookups use itemsErr; on err → continue (worktree/branch kept). ✅
5. nextFor: uses mainBranchErr; on err returns next(it) (store.go:607-610). ✅
6. Wrappers mainBranch/ensureIntegration/acquireRunLock in cmd_must.go:171-185 with old signatures; sole caller cmd_run.go:109 still compiles. ✅
7. Gate PASS (format, lint, test, build). ✅

Lock-format check: test writes pid-only lock file; activeRunLog (git.go:257-266) explicitly supports pid-only files, so the test setup is valid.
Constraints: messages byte-identical (all three verified against packet); cmdLand and runner files untouched; diff confined to the four packet files. No leftover debug code; test is non-tautological (byte-exact message compare, real live pid).

## Findings
- [nit] `internal/factory/git.go:219`: the ensureIntegrationErr busy branch (second clause of AC1) has no automated test. Scenario: a future refactor back to die/exit here passes the suite. Compliant with the packet, which scoped Verify to TestAcquireRunLockErrActive; inspection confirms correctness.
- [nit] `factory test internal/factory` (the packet's repro command) mis-resolves to `./internal` and fails "no Go files" — pre-existing test-runner arg quirk, unrelated to this commit; `factory test internal/factory/runlock_test.go` passes.

Test/gate evidence: factory test internal/factory/runlock_test.go → PASS; factory gate --item 70 --task 1 → PASS (format, lint, test, build).
