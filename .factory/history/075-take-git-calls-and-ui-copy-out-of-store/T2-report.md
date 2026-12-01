Status: done
Gate: PASS (format, lint, test, build)

## Changed
- `internal/factory/git.go`: added `rerunPlan(s, it, n, ts) (affected []int, from string)` — the plan half of the old `markRerunErr` (tn lookup, `featureWorktree`/`dirExists` git check, selection loop with `merge-base --is-ancestor`, `rev-parse <sha>^` for `from`, empty when no git or rev-parse fails); moved the `gitOut` and `findRoot` gitx delegates here among the other delegates; moved `needsYouErr` whole (comment included) next to `parkWorktree`.
- `internal/factory/store.go`: replaced `markRerunErr` with `resetTasksErr(it, n, affected, from, why) error` — same SQL and messages, rows only: per-task todo reset, `rerun_from` when `from != ""`, `rerun:` event, judging → building; removed the `gitOut`/`findRoot` delegates and the now-unused `factory/internal/gitx` import; removed `needsYouErr` (moved). `isNeedsYou` stays.
- `internal/factory/cmd_must.go`: `markRerun` wrapper body (signature unchanged) is now `tasksErr` → `rerunPlan` → `resetTasksErr`; no call sites touched.
- `internal/factory/layering_test.go`: added `TestStoreGoHasNoGitOrUI`.

## Tests
- `TestStoreGoHasNoGitOrUI` in `internal/factory/layering_test.go`: store.go contains none of `gitx.`, `gitOut(`, `gitRun(`, `findRoot(`, `featureWorktree(`, `parkWorktree(`, `mainBranch`, `nextStep`, `exec.Command`. Written first; failed pre-implementation (flagged gitx./gitOut(/findRoot(/featureWorktree(/parkWorktree(), all in the excerpt), passes now.
- `TestMarkRerun` in `internal/factory/rerun_test.go`: unchanged file, passes — rerun behaviour (ancestry-selected [2 3], rerun_from, judging→building) preserved.
- Full gate `factory gate --item 75 --task 2`: PASS on format, lint, test, build.

## Follow-ups
- Not done (out of scope): the two `exec.Command`/`nextStep` substrings in AC3 were already absent from store.go (T1 + TestFactoryGitHelpersDelegate), so nothing to evict for them.
- Micro-equivalence note: `rerun_from` is now written when `from != ""` instead of under `hasGit && rev-parse ok`; equivalent, since `rerunPlan` only sets `from` on a successful rev-parse, and a successful rev-parse never yields an empty sha.
