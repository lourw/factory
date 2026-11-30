## Goal
A job that dies deterministically (e.g. a missing task row) would be relaunched every loop iteration. Count crashes per item and stop launching an item after 2 crashes in the same run.

## Read first (only these; use the line ranges)
Line numbers assume T1's `runJob` is in the tree (it is on this feature branch; at pre-rebase 29ebf45 `launch` is at 358 — T1's 16-line `runJob` shifts it to 374).
- `internal/factory/run.go:42-69`: `runner` fields (`mu` 49, `groomed` 56, `held` 60)
- `internal/factory/run.go:78-86`: `newRunner` map initialisation (return literal 83-85)
- `internal/factory/run.go:358-372`: `runJob` with the recover branch added by T1 (crash log at 368)
- `internal/factory/run.go:374-386`: start of `launch`: in-flight loop 376-383 with the `busy` check at 377, groom-candidate `plan backlog` append at 384-386
- `internal/factory/jobcrash_test.go:10-36`: `TestRunJobCrashDoesNotExit`: test to extend the file from

## Do
1. Add field `crashes map[int]int // item id → job crashes this run (guarded by mu)` to `runner`, inside the `mu`-guarded block next to `groomed`; initialise it in the `newRunner` return literal (line 85).
2. In `runJob`'s recover branch, after the `"job crashed"` log (line 368): lock `r.mu`, `r.crashes[it.ID]++`, read the count, unlock. If the count is ≥ 2, also log `"%s skipped for the rest of this run after %d job crashes"` with `tag(it)` and the count (call `r.log` after unlocking: `log` takes `r.mu` itself, `run.go:91-95`).
3. Add `func (r *runner) crashedOut(id int) bool` that returns `r.crashes[id] >= 2` under `r.mu`; place it between `runJob` and `launch`.
4. In `launch`, in the in-flight loop, `continue` when `r.crashedOut(it.ID)` (next to the existing `busy` check at 377). Also skip a groom candidate if it crashed out: at 384-386, only append the `plan backlog` action when `!r.crashedOut(it.ID)`.

## Verify
- Add test `TestRunJobCrashLimit` in `internal/factory/jobcrash_test.go`, copying `TestRunJobCrashDoesNotExit`'s setup (`newTestStore(t)`, `addItem`, `newRunner(s, 2)`, temp file as `r.logFile`): run `r.runJob(it, "build T1", func(){ r.s.item("999") })` twice (drain `r.done` each time); assert `r.crashedOut(it.ID)` is false after the first and true after the second, and the log file contains `skipped for the rest of this run after 2 job crashes`.
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~35 changed lines across 2 files.
- Don't touch: `nextAction` and the job functions.

## Out of scope
- Persisting crash counts across runs or parking the item.
