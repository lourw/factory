Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: worktreeTop, branchExists, isAncestor, gitRun, treeKey, isClean, gitPathExists, rebaseInProgress, mergeInProgress, conflictedFiles, worktreeOwners, removeWorktree are now one-line delegations to internal/gitx (Top, BranchExists, IsAncestor, Run, TreeKey, IsClean, PathExists, RebaseInProgress, MergeInProgress, ConflictedFiles, WorktreeOwners, RemoveWorktree) with short "see gitx.X" doc comments; added `factory/internal/gitx` import. Kept `os/exec` (still used by the bash hook runner) and syscall/crypto (still used).
- `internal/factory/store.go`: gitOut and findRoot delegate to gitx.Out / gitx.FindRoot; dropped now-unused `os/exec`, added `factory/internal/gitx`.
- `internal/factory/layering_test.go`: new guard test.
## Tests
- `TestFactoryGitHelpersDelegate` in `internal/factory/layering_test.go`: fails if git.go or store.go contain `exec.Command("git"`; written first and observed failing on both files, passes after delegation.
- `factory test internal/factory/...`: PASS — existing git tests (incl. gate_cache_test.go treeKey) keep passing.
- `factory gate --item 74 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- `factory test internal/factory` treats the bare path as `./internal` (no Go files) and setup-fails; `internal/factory/...` works. Packet verify line could use the `...` form.
- Call sites untouched, per packet constraint; ~92 deleted / 33 added lines in git.go+store.go plus the new test (slightly over the ~60 estimate because 12 helpers were delegated).
