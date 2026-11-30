## Goal
Blocked tasks trigger the rescope overseer job automatically. The give-up paths stop parking; they just mark the task blocked.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:538-619`: `nextAction` (the `fixes >= 2` park on 575-580 and the `blocked` park loop on 598-602 are the two to replace)
- `internal/factory/run.go:950-1013`: `buildJob` (`blockAndPark` callers on 976, 990, 1005)
- `internal/factory/run.go:1057-1075`: `failRound`, `blockAndPark`
- `internal/factory/run.go:900-923`: `planJob` for the shape of an overseer job + reload
- `Store.needsYou` and `Item.Rescopes` from T2; `factory brief rescope` from T1

## Do
1. Rename `blockAndPark` (1070-1075) → `block`: keep the task UPDATE + event, drop the `r.s.park` call, log `"%s T%d blocked: %s"`. Update all callers (buildJob x3 on 976, 990, 1005, and failRound on 1063).
2. In `nextAction`, `fixes >= 2` branch (575-580): keep marking the task blocked, then fall through (`continue`) instead of `return park(...)`, so the blocked handling below runs. Also set that task's status to `blocked` in the in-memory `ts` snapshot (taken at the top of `nextAction`) — the loops below read `ts`, not the DB, so without this the dry-mode path parks "no runnable task". Don't run other tasks first if the blocked one has dependents; nextRunnable already skips them.
3. Replace the blocked park loop (598-602) with:
   - `it.Rescopes >= maxRescopes` (const 2) → if dry return `&action{label: "needs you: ...", it: it}`, else `r.s.needsYou(it, fmt.Sprintf("T%d still blocked after %d rescopes: %s", ...))`, log, return nil.
   - otherwise `return &action{prio: 0, it: it, label: "rescope", fn: func() { r.rescopeJob(it) }}`.
4. Add `func (r *runner) rescopeJob(it Item)`: `out, alive := r.agent("factory-overseer", it, "rescope", fmt.Sprintf("rescope %d", it.ID), featureWorktree(r.s, it))`; `!alive` → return. If DECISION is empty and `r.agentDied(it, "rescope")` → return. `r.s.exec("UPDATE items SET rescopes=rescopes+1 WHERE id=?")`, reload. If DECISION != `rescoped`, or any task is still `blocked`, call `r.s.needsYou(it, "rescope: "+orDash(REASON))`. Otherwise reset `fixes=0` on `todo` tasks, add the event `"rescoped: <reason>"`, and log `"%s rescoped (%d/%d): %s"`.

## Verify
- Add `TestNextActionRescopesBlocked` in `internal/factory/run_test.go`: building item with T1 `blocked` → `newRunner(s,1).nextAction(it, true).label == "rescope"`; with `rescopes=2` → label starts with `needs you`; T1 `failed` with `fixes=2` (dry) → label `rescope`. Use `addItem` + direct `s.exec` setup; dry mode touches no git.
- `factory gate`.

## Constraints
- ~70 lines in run.go + test. Leave the other `s.park` call sites (worktree 413, setup 421, refresh 652/666, planner 907/918, judge 1101-1107, merge 1182-1221) alone: a later item handles them.
- The e2e script `test/e2e/run.sh` asserts "C parked" for a FAILVERIFY item (line 59); it isn't in the gate. Leave it to the follow-up item.
