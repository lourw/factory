Verdict: PASS

## AC check
- AC1: ⚠️ weak test — core behavior verified by TestGiveUpRebaseRecordsNote (note contains "a.txt" in meta factory_conflict, mergePaused stays "", rebaseGaveUp set, later syncFactory(Item{}) returns true with HEAD unchanged → no rebase retry, merging continues). But the "a later successful sync clears the note" clause is implemented (run.go:1289, 1302, 1323) with no test asserting the clear.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/sync_conflict_test.go:62-70`: no assertion covers note-clearing. Scenario: delete the `setFactoryConflict("")` calls in syncFactory → gate still green, stale note persists into T2 display. Fix: after a conflict note exists, fast-forward main so isAncestor holds (or fresh runner with rebaseGaveUp false) and assert `s.factoryConflict() == ""` after syncFactory.
- [nit] `internal/factory/sync_conflict_test.go:52`: only checks the note contains "a.txt"; the exact prefix "factory conflicts with main: " is unasserted, so T2's consumer contract isn't pinned. Fix: assert the full note string.

## Notes
- Diff matches the packet exactly: giveUpRebase, rebaseGaveUp field, guard placement after the ancestor check, files captured pre-overseer, `_, alive :=` fix, doc-comment update; pauseMerges and the !rebaseInProgress failure path untouched; no mergeJob/summary/board changes (git show --stat: run.go +41/-5, new test +71).
- Not a finding: guard returns before the !isClean reset, but giveUpRebase's `rebase --abort` restores the worktree, and the packet prescribed this placement.
- `factory test internal/factory/sync_conflict_test.go` PASS; `factory gate --item 61 --task 1` PASS (format, lint, test, build).
