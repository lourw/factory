## Goal
The three git.go helpers that exit return errors; exiting wrappers with the old names go to cmd_must.go so callers keep compiling.

## Read first (only these; use the line ranges)
- `internal/factory/git.go:180-221`: `mainBranch`, `ensureIntegration`
- `internal/factory/git.go:258-263`: `acquireRunLock`
- `internal/factory/git.go:444-519` (`gc`): its three `s.items(...)` calls (459, 467, 507)
- `internal/factory/store.go:584-611` (`nextFor`): calls `mainBranch` (607)
- `internal/factory/runlock_test.go:1-40`: live-pid lock test pattern to copy

## Do
1. `mainBranchErr(s *Store) (string, error)`: same logic; the die becomes `errors.New("can't determine the main branch; pass --main <branch>")`; `setMetaErr` error is returned.
2. `ensureIntegrationErr(s *Store) (string, error)`: replace `git(...)` with `gitOut(...)` and return its error; the die becomes `fmt.Errorf("the factory branch is checked out in %s; switch away from the factory branch first", owner)`; return the `MkdirAll` error.
3. `acquireRunLockErr(root, logPath string) error`: `fmt.Errorf("a factory run is already active (pid %d)", pid)`; return the `WriteFile` error.
4. `gc`: use `s.itemsErr`; on error `continue` (keep the worktree/branch).
5. `nextFor` (store.go): use `mainBranchErr`; on error return `next(it)`.
6. Add exiting wrappers `mainBranch`, `ensureIntegration`, `acquireRunLock` to cmd_must.go with the old signatures.
7. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestAcquireRunLockErrActive` in `internal/factory/runlock_test.go`: start `sleep 30`, write its pid to `lockPath(root)` (as `TestStopRunSignalsLockedPid` does), then `acquireRunLockErr(root, "x")` returns an error equal to `a factory run is already active (pid <pid>)`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~60 changed lines across git.go, store.go, cmd_must.go and the test. Messages byte-identical.
- Don't touch: cmdLand, runner files.
