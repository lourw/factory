Verdict: PASS

## AC check
- AC1: ✅ TestLandFactoryFastForwards (land_test.go:45) calls landFactory on a repo where factory is 1 ahead of main, asserts err == nil, `git rev-parse main` == `git rev-parse factory`, and a logged line contains "commit(s) landed". Fails if the fast-forward or the logf line regresses.
- AC2: ✅ TestLandFactoryNoFactoryBranch (land_test.go:69) asserts a non-nil error containing "no `factory` branch"; reaching the assertion at all proves the process was not exited (a die() would kill the test binary). git.go:310 now returns fmt.Errorf, no die on that path.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/land_test.go:24-25,33-34`: os.WriteFile and `git add` errors are ignored; a failure surfaces only as the later t.Fatalf. Copied pattern from history_stage_test.go as the packet instructed, so acceptable.

## Notes
- Diff matches the packet line-for-line: every die→fmt.Errorf with identical text, Printf/Println→logf with newline stripped, syncTags closure→logf, post_land warning stays on stderr without erroring, teardown defer kept, final return nil (git.go:375).
- cmdLand is the packet's exact shape (git.go:378-393); `mb := mainBranch(s)` correctly re-derived inside the push block (pure config read). Only behavior delta is the accepted --push-on-already-landed nuance, explicitly sanctioned.
- Scope clean: only git.go and land_test.go touched; no run.go/main.go changes; no debug leftovers.
- `factory test internal/factory/land_test.go` PASS; `factory gate --item 51 --task 1` PASS (format, lint, test, build).
