Verdict: PASS

## AC check
- AC2: ✅ cmdLand (cmd_land.go), cmdGC (cmd_land.go:45), cmdInstall (cmd_install.go), cmdStale (cmd_stale.go) all in cmd_*.go; exiting wrappers storeRefs/refs/checkTask in cmd_must.go:193/197/203. TestLibraryGitFilesDoNotExit (exit_test.go:64) loops git.go, stale.go, install.go, history.go, history_project.go — tags.go correctly omitted (deleted by 6128b2e, confirmed via git log --diff-filter=D). exitingCalls is a real AST scan for die/check/os.Exit/cmd_must-declared names — reintroducing a violation would fail it. Focused runs of exit_test.go and store_err_test.go PASS; full gate (format/lint/test/build) PASS.
- Packet Verify: TestCheckTaskErrClosedDB present (store_err_test.go:95); meaningful — checkTaskErr propagates the refsErr `s.db.Query` error (stale.go:229-231 → 155-157), so a swallowed error or exit-form regression fails the test.
- Constraints: ✅ diff is only store_err_test.go (+8); no runner or cmd_* caller churn; no leftover debug code.

## Findings
- [nit] `internal/factory/stale.go:155`: refsErr uses raw `s.db.Query`/`rows.Scan` while sibling helpers use the execErr-style wrappers. Errors are returned correctly and the exit guard passes; style only.
- Note (not code): `factory test <dir>` mis-resolves package args (drops last path segment → "no Go files in .../internal"); pass a test file path instead. Pre-existing tooling quirk, unrelated to this commit.
