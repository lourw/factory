## Problem
store.go is meant to become the internal/store package, but it still knows about git and about the CLI's wording: it defines the `gitOut`/`findRoot` delegates, `markRerun` walks commit ancestry in the feature worktree (`featureWorktree`, `gitOut merge-base`), the parking helper moves worktrees (`parkWorktree`), and `nextStep`/`next`/`nextFor` hold the "next step" strings that board and show print (and `nextFor` asks git whether main contains the merge). This slice moves those pieces out so store.go only reads and writes rows.

## Acceptance criteria
- **AC1**: `nextStep`, `next` and `nextFor` live in ui.go and the board/show "next" text is unchanged (`TestNextForMerged` and the groom tests pass as-is)
- **AC2**: `markRerun` behaves as today (`internal/factory/rerun_test.go` passes unchanged) but is split: `rerunPlan(s, it, n) ([]int, string)` in git.go computes the affected tasks and the rerun base from git, and `resetTasksErr(it, n, affected, from, why) error` in store.go only writes rows
- **AC3**: `TestStoreGoHasNoGitOrUI` in `internal/factory/layering_test.go` fails if store.go contains any of `gitx.`, `gitOut(`, `gitRun(`, `findRoot(`, `featureWorktree(`, `parkWorktree(`, `mainBranch`, `nextStep`, `exec.Command`; it passes

## Out of scope
- Creating the internal/store package (next slice).
- Store methods in other files (cmd_gate.go, stale.go, cmd_doc.go, git.go).

## Assumptions
- Requires the gitx item merged (git.go helpers delegate to gitx; `layering_test.go` exists).
- Item 046 removed `Store.park`; if a replacement in store.go (e.g. `needsYou`) moves worktrees, split it like markRerun: the worktree move goes to a git.go helper the callers call first, the store function only writes rows.
