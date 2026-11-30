Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `factoryConflictKey`/`factoryConflict`/`setFactoryConflict` next to syncFactory; added `rebaseGaveUp atomic.Bool` to runner; added `giveUpRebase` (abort rebase, record "factory conflicts with <main>: <files>" note, set flag, log needs-you). syncFactory: clears the note on the ancestor early-return and both successful rebase paths; returns true early when `rebaseGaveUp` is set; captures `files := conflictedFiles(fw)` before the overseer call; the unresolved branch now calls `giveUpRebase` and returns true instead of pausing merges (`res` → `_`); doc comment updated.
- `internal/factory/sync_conflict_test.go`: new test.
## Tests
- `TestGiveUpRebaseRecordsNote` in `internal/factory/sync_conflict_test.go`: on a real rebase conflict, `giveUpRebase` aborts the rebase, records a note containing the conflicted file, sets `rebaseGaveUp`, and leaves `mergePaused` empty; a following `syncFactory` returns true with HEAD unchanged (no rebase attempt, no agent).
## Follow-ups
- Out of scope: displaying the note (T2), land refusal (T3).
- Pre-existing flake, not touched: `TestEarlierTasks` (brief_test.go:66) forbids the substring "f2" in the whole brief, but the brief embeds the sha1[:6] prefix of `t.TempDir()` in the worktree path, so it fails ~2% of runs when that hash contains "f2" (this repo hit it once mid-task; a rerun passed). Worth a separate fix (e.g. anchor the check to "- f2" line or scrub the worktree line).
