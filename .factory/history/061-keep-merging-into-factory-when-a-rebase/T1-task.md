## Goal
On an unresolved overseer rebase, abort, record a needs-you note in meta, and keep merging. Try the rebase at most once per run.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:1280-1332`: `syncFactory`, `syncTags`, `pauseMerges`
- `internal/factory/run.go:47-83`: `runner` struct (has `stopping`/`killed` atomic.Bool fields at 81-82)
- `internal/factory/git.go:164-176`: `rebaseInProgress`, `conflictedFiles`
- `internal/factory/store.go:264-272`: `meta` / `setMeta`
- `internal/factory/history_stage_test.go:12-31`: throwaway git repo setup to copy

## Do
1. In run.go (near syncFactory) add:
   ```go
   const factoryConflictKey = "factory_conflict"
   func (s *Store) factoryConflict() string { return s.meta(factoryConflictKey) }
   func (s *Store) setFactoryConflict(note string) {
       if note == "" { s.exec("DELETE FROM meta WHERE key=?", factoryConflictKey); return }
       s.setMeta(factoryConflictKey, note)
   }
   ```
2. Add `rebaseGaveUp atomic.Bool` to the runner struct (next to `stopping`/`killed` at run.go:81-82) with a comment ("an unresolved rebase onto main this run; don't retry").
3. Add `func (r *runner) giveUpRebase(fw string, files []string)`: `gitRun(fw, "rebase", "--abort")`; note := "factory conflicts with " + mainBranch(r.s) + ": " + strings.Join(files, ", ") (use orDash on an empty join); `r.s.setFactoryConflict(note)`; `r.rebaseGaveUp.Store(true)`; `r.log("needs you: %s; merging into factory continues, land waits", note)`.
4. In `syncFactory`:
   - After the `isAncestor` early return check succeeds, also call `r.s.setFactoryConflict("")` before `return true`; same after both successful rebase paths (`rebased onto` and `rebase conflicts resolved`).
   - Right after that ancestor check, add `if r.rebaseGaveUp.Load() { return true }`.
   - After the `!rebaseInProgress(fw)` branch, capture `files := conflictedFiles(fw)` before calling the overseer.
   - Replace the unresolved branch body (`gitRun(fw, "rebase", "--abort")` + `pauseMerges(...)` + `return false`) with `r.giveUpRebase(fw, files); return true`.
   - The overseer call (run.go:1306) is `res, alive := r.agent(...)`; after that replacement `res` is unused and the build fails — change it to `_, alive := r.agent(...)`.
   - Update the doc comment: unresolved conflicts record a note and merging continues.

## Verify
Add `internal/factory/sync_conflict_test.go`:
- `TestGiveUpRebaseRecordsNote`: git repo (`git init -q -b main`, copy setup from history_stage_test.go); commit a.txt="base"; `git checkout -q -b factory`, commit a.txt="factory"; `git checkout -q main`, commit a.txt="main"; `git checkout -q factory`; `git rebase main` (expect failure). `s := openStore(dir, true)`; `r := newRunner(s, 1)`; `r.giveUpRebase(dir, conflictedFiles(dir))`. Assert `rebaseInProgress(dir)` is false, `s.factoryConflict()` contains "a.txt", `r.rebaseGaveUp.Load()` is true, `r.mergePaused == ""`.
- In the same test, then set `r.factoryWT = dir` and assert `r.syncFactory(Item{})` returns true and the factory HEAD sha is unchanged (no rebase attempted, no agent launched).
- `factory test internal/factory/sync_conflict_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~35 changed lines in run.go, ~40 test lines. If it's much bigger, stop and report.
- Keep `pauseMerges` and the non-conflict failure path as they are.
- Don't touch: mergeJob, summary, board code (next task).

## Out of scope
- Displaying the note (T2), land refusal (T3).
