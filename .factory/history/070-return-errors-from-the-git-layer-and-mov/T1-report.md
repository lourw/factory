Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: `mainBranch` → `mainBranchErr` (die → `errors.New("can't determine the main branch; pass --main <branch>")`, returns `setMetaErr` error); `ensureIntegration` → `ensureIntegrationErr` (`git` → `gitOut` with error returned, die → `fmt.Errorf("the factory branch is checked out in %s; switch away from the factory branch first", owner)`, returns `MkdirAll` error); `acquireRunLock` → `acquireRunLockErr` (die → `fmt.Errorf("a factory run is already active (pid %d)", pid)`, returns `WriteFile` error); `gc` now uses `s.itemsErr` at all three call sites and `continue`s on error (keeps the worktree/branch).
- `internal/factory/store.go`: `nextFor` uses `mainBranchErr`; on error returns `next(it)`.
- `internal/factory/cmd_must.go`: added exiting wrappers `mainBranch`, `ensureIntegration`, `acquireRunLock` with the old signatures so callers keep compiling.
- `internal/factory/runlock_test.go`: added `TestAcquireRunLockErrActive`.
## Tests
- `TestAcquireRunLockErrActive` in `internal/factory/runlock_test.go`: with a live pid in `lockPath(root)` (started `sleep 30`), `acquireRunLockErr(root, "x")` returns exactly `a factory run is already active (pid <pid>)` without exiting. Written first; failed to build before the change.
- `factory test internal/factory/runlock_test.go`: PASS. Full gate (`factory gate --item 70 --task 1`): PASS on format, lint, test, build.
## Follow-ups
- None; cmdLand and runner files untouched, no callers changed (wrappers preserve old names).
