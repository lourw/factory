## Problem
Everything lives in one package, internal/factory, and git process helpers are scattered across it: `gitOut` and `findRoot` sit in store.go (~122-153), the rest (`gitRun`, `branchExists`, `isAncestor`, `treeKey`, `isClean`, the in-progress checks, `conflictedFiles`, `worktreeOwners`, `removeWorktree`, `worktreeTop`) in git.go. None of them need the Store. Pulling them into their own package is the first step of splitting internal/factory into layers (store, git, commands) and makes them testable in isolation.

## Acceptance criteria
- **AC1**: package `factory/internal/gitx` exports `Out`, `Run`, `BranchExists`, `IsAncestor`, `TreeKey`, `IsClean`, `PathExists`, `RebaseInProgress`, `MergeInProgress`, `ConflictedFiles`, `WorktreeOwners`, `RemoveWorktree`, `FindRoot` and `Top` with today's behaviour, covered by tests against a temporary repo in `internal/gitx/gitx_test.go`
- **AC2**: internal/gitx imports only the standard library (`TestGitxImportsOnlyStdlib`)
- **AC3**: internal/factory's git.go and store.go no longer start git processes themselves: their helpers are one-line delegations to gitx (`TestFactoryGitHelpersDelegate` finds no `exec.Command("git"` in either file)

## Out of scope
- Replacing the delegating helpers at their ~120 call sites with direct `gitx.` calls (a later slice).
- Helpers that need the Store (`worktreesBase`, `slotPath`, `featureWorktree`, `mainBranch`, `ensureIntegration`, ...): they stay in internal/factory.
- inline.go's `git show` call.

## Assumptions
- Requires the R1 series merged (store errors through "Enforce that only command files and main.go exit"): `git()` already lives in cmd_must.go and is not moved.
- Module path is `factory` (go.mod), so the import is `factory/internal/gitx`.
