## Goal
store.go stops calling git: `markRerun`'s ancestry walk moves to git.go, the `gitOut`/`findRoot` delegates move to git.go, `needsYouErr`'s `parkWorktree` call moves with them, and a test locks it in.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:690-740`: `markRerunErr` (its check wrapper `markRerun` is at `cmd_must.go:139-143`)
- `internal/factory/store.go:112-120`: `gitOut`, `findRoot` (one-line delegates to gitx)
- `internal/factory/store.go:762-770`: `needsYouErr` (the `parkWorktree(s, it)` call AC3 forbids in store.go)
- `internal/factory/rerun_test.go:1-45`: behaviour to preserve (calls `s.markRerun(it, 2, ...)` at line 40)
- `internal/factory/layering_test.go`: `TestFactoryGitHelpersDelegate` for test style (os.ReadFile + strings.Contains)
Ranges are at the factory tip 5c3550a; your wip branch also carries T1 (d580b0e), which moved ~50 lines out of store.go above `markRerunErr` — locate by function name if a range reads off.

## Do
1. git.go: add `func rerunPlan(s *Store, it Item, n int, ts []Task) (affected []int, from string)` — the plan half of `markRerunErr`, moved verbatim: the `tn` lookup and `dir := featureWorktree(s, it)` / `hasGit := tn.Sha != "" && dirExists(dir)` (store.go:698-705), the selection loop (707-718: task n itself; built/verified tasks whose sha descends from task n's sha via `gitOut(dir, "merge-base", "--is-ancestor", tn.Sha, t.Sha)` when the worktree exists, else tasks after n), and the `rev-parse <sha>^` for `from` (724-729; `from` empty when there's no git or rev-parse fails).
2. store.go: replace `markRerunErr` (690-740) with `func (s *Store) resetTasksErr(it Item, n int, affected []int, from, why string) error`: the `UPDATE tasks SET status='todo', sha='', fixes=0, updated=? WHERE item_id=? AND n=?` per affected task, `UPDATE items SET rerun_from=?` when `from != ""`, the `rerun:` event (`s.eventErr(it.ID, "task", "rerun: "+why+" ("+taskList(affected)+")", n)`), and judging → building. Same SQL and messages as today.
3. cmd_must.go: change the `markRerun(it, n, why) []int` wrapper's body (139-143; signature unchanged) to `ts, err := s.tasksErr(it); check(err); affected, from := rerunPlan(s, it, n, ts); check(s.resetTasksErr(it, n, affected, from, why)); return affected`.
4. Move the `gitOut` and `findRoot` delegates (store.go:112-120, with their `// gitOut: see gitx.Out.` comments) to git.go among the other gitx delegates, and drop the now-unused `"factory/internal/gitx"` import from store.go (line 13) — the delegates were its only use there.
5. Move `needsYouErr` (store.go:762-770, comment included) unchanged to git.go, next to `parkWorktree` (git.go:71-87): AC3 forbids `parkWorktree(` in store.go and the spec names the parking helper as part of this slice. Leave `isNeedsYou` in store.go; change no call site.
6. Add `TestStoreGoHasNoGitOrUI` to `internal/factory/layering_test.go`: read store.go, fail for each forbidden substring listed in AC3 that it contains.
7. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestStoreGoHasNoGitOrUI` as above; after steps 1-5 store.go must contain none of AC3's substrings (`gitx.`, `gitOut(`, `gitRun(`, `findRoot(`, `featureWorktree(`, `parkWorktree(`, `mainBranch`, `nextStep`, `exec.Command`) — `mainBranch`/`nextStep` are already gone via T1.
- `factory test internal/factory` (rerun_test.go unchanged), then the full gate.

## Constraints
- ~100 changed lines across store.go, git.go, cmd_must.go and the test.
- Don't touch: cmd_doc.go's call to `markRerun`; the `needsYouErr`/`needsYou` call sites (decision.go, jobs.go, merge.go, scheduler.go, integration.go, groom_test.go); `nextStep`/`next`/`nextFor` (already in ui.go from T1 — don't re-move).

## Notes
- DECIDED: `needsYouErr` moves whole to git.go rather than hoisting the `parkWorktree` call into its ~12 call sites — least risk of dropping a park; git.go already hosts store-level worktree helpers (`ensureIntegrationErr`).
