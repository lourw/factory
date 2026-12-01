## Goal
`nextAction(it Item) decision` has no `dry` flag and no side effects; `launch` applies its decision; `dryRun` prints the label.

## Read first (only these; use the line ranges)
- `internal/factory/scheduler.go:176-222` (`launch`): calls `r.nextAction(it, false)`
- `internal/factory/scheduler.go:226-317` (`nextAction`): branches to convert
- `internal/factory/runner.go:120-151` (`dryRun`): calls `r.nextAction(it, true)`
- `internal/factory/decision.go` (`decision`, `apply`) and `internal/factory/scheduler.go` (`staleGate`, now `staleGate(it, t) decision`): from T2

## Do
1. Change the signature to `func (r *runner) nextAction(it Item) decision`. Convert each branch to return a decision instead of acting; use `job.label` as `label` whenever there's a job:
   - pending `rerun_from` → set `d.reset = rf` and keep deciding (all following returns carry it: build the decision in a local `d` and fill fields).
   - all verified → `d.judging = true`, `d.label = "judge"`, `d.job = &action{prio: 0, it: it, label: "judge", fn: func() { r.judgeJob(it) }}` (no recursion).
   - failed with `Fixes >= 2` → `d.block = t.N` (in `apply` an empty `d.blockNote` means today's plain `UPDATE tasks SET status='blocked'`, not `r.block`: no new event or log), set `ts[i].Status = "blocked"` locally and keep deciding; the blocked scan below fills rescope or needs-you.
   - needs-you branches (blocked task with `Rescopes >= maxRescopes`, no tasks, no runnable task) → add a `park string` field to `decision` in `decision.go`; set `d.park = reason`, `d.label = "needs you: " + reason`; in `apply`, when `d.park != ""` call `r.s.needsYou(it, d.park)` and `r.log("%s needs you: %s", tag(it), d.park)` — exactly what the `needsYou` closure does today.
   - stale: `sd := r.staleGate(it, t)`; copy its `fixRefs`, `unhold`, `hold`, `block`, `blockNote`, `job`, `label` into `d` (keep `d.reset`); if `sd.label != ""` (bad refs: hold, block or refresh) return `d`; else continue to the build job. Note: today a still-stale block falls through and also returns a build action; returning here fixes that, intentionally.
   - merging paused → empty decision. Other jobs (plan, fix, verify, build, judge, merge) → `d.job` + `d.label`.
   - Delete the `needsYou` closure; nextAction must not call `r.s.needsYou`, `r.s.exec`, `r.s.setStatus`, `gitRun` or `r.log`.
2. `launch`: `if a := r.apply(it, r.nextAction(it)); a != nil { acts = append(acts, *a) }`.
3. `dryRun`: `d := r.nextAction(it)`; print `d.label`, or `-` when empty.
4. Caveat: after a judging decision, `apply` reloads the item; build the judge job's closure so it calls `r.judgeJob(r.reload(it))` or rely on judgeJob reloading (it does: `it = r.reload(it)`).

## Verify
- Add `TestNextActionIsPure` in `internal/factory/groom_test.go`: item `building` (`s.exec("UPDATE items SET status='building', rerun_from='abc' WHERE id=?", ...)`) with T1 `verified`; `d := r.nextAction(r.reload(it))`; assert item status still `building`, `s.rerunFrom(it.ID) == "abc"`, `d.reset == "abc"`, `d.judging`, `d.label == "judge"`.
- Add `TestApplyMovesToJudging`: same item with `rerun_from=''`; `a := r.apply(it, r.nextAction(it))` → item status `judging`, `a != nil && a.label == "judge"`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~80 changed lines in scheduler.go plus the `park` field and case in decision.go, plus tests. Log strings and dry-run labels stay identical.
- Don't touch: jobs.go, merge.go, agent.go.

## Out of scope
- Error handling for store calls (a later item).
