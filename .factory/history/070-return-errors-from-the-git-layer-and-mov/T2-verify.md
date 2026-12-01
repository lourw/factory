Verdict: PASS

## AC check
- AC2: ✅ cmdLand/cmdGC/teardownLand in cmd_land.go, cmdInstall/writeInstalled in cmd_install.go, cmdStale/staleReport/staleCount/briefRefresh in cmd_stale.go (byte-identical moves, d3888d7). TestLibraryGitFilesDoNotExit exists and passes (factory test internal/factory/exit_test.go → PASS; full gate PASS). Caveat: test omits tags.go, which AC2 lists — tags.go was deleted repo-wide in 6128b2e (ancestor of the T1 base); listing it would make exitingCalls t.Fatalf on parse, so the omission is correct and the criterion's substance (no exits in the five existing library files) is enforced.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/exit_test.go:65`: file list omits tags.go per AC2 wording. Scenario: none possible today — file doesn't exist; adding it fails the test with a parse error. Fix: update the AC (or guard with os.Stat if tags.go ever returns).
- [nit] packet Verify command `factory test internal/factory` fails "FAIL ./internal [setup failed]" because test_focused is `go test ./$(dirname {})` → `go test ./internal`. Pre-existing harness quirk, not this commit; `factory test internal/factory/exit_test.go` runs the whole package and passes.
- [nit] `internal/factory/scheduler.go:322`, `internal/factory/integration.go:46` still call the exiting wrappers (s.checkTask, s.storeRefs). Outside AC2's file list, so not a violation; likely cleanup for a later task.

Notes: fix commit 101aa41 converts exit sites (landFactory → gitOut/mainBranchErr; refBase/storeRefs/refs/checkTask → *Err with check-wrappers kept in cmd_must.go, all still called). Wrappers preserve old die-on-error behavior; refsErr doesn't check rows.Err() but that matches the pre-move code. No leftover debug code; test is non-tautological (AST scan flags cmd_must.go decls, would fail if e.g. mainBranch returned to git.go).
