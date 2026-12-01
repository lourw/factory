## Goal
Introduce `decision` and `(r *runner) apply`, and turn `staleGate` into a pure function returning a decision. `nextAction` keeps its `dry` flag for now and applies staleGate's decision itself.

## Read first (only these; use the line ranges)
- `internal/factory/runner.go:65-70`: `action`
- `internal/factory/scheduler.go:235-323` (`nextAction`): the stale call site `if a := r.staleGate(it, t, dry); a != nil || r.held[it.ID] != ""` (288), the rerun reset block (249-255) and the judging transition (256-262)
- `internal/factory/scheduler.go:325-360` (`staleGate`): every effect it has: `checkTask(.., !dry)` remaps shifted refs, logs them, edits `r.held`, and blocks the task (via `r.block`) when still stale after refresh. There is no park any more: the `parked` status was removed; do not reintroduce `.park(`
- `internal/factory/jobs.go:230-235` (`block`): what the still-stale path calls: `UPDATE tasks SET status='blocked'` + event + `%s T%d blocked: %s` log; call it as-is, don't edit it
- `internal/factory/stale.go:210-233` (`checkTask`): with `fix=false` it only classifies

## Do
1. In scheduler.go add:
   ```go
   // decision is what an in-flight item needs next. nextAction and staleGate compute it
   // without side effects; apply performs it (live loop); dryRun prints label.
   type decision struct {
       label     string  // what dry run prints ("" prints "-")
       job       *action // job to launch, or nil
       reset     string  // rerun base: hard-reset the worktree to it and clear rerun_from first
       judging   bool    // move the item to judging first
       fixRefs   int     // task whose shifted packet refs get remapped (0: none)
       unhold    bool    // forget a --stale=hold hold
       hold      string  // --stale=hold: hold the item with this reason
       block     int     // task to mark blocked, packet still stale after refresh (0: none)
       blockNote string  // reason for block: task note, event and blocked log
   }
   ```
2. Add `func (r *runner) apply(it Item, d decision) *action` performing, in this order, exactly what the current code does for each field: reset (the `gitRun reset -q --hard`/`clean -fdq` on `featureWorktree`, `UPDATE items SET rerun_from=''`, the `rerun: worktree reset to` log with `rf[:min(8, len(rf))]`), judging (`setStatus(it, "judging", "all tasks verified")`, then `it = r.reload(it)`), fixRefs (`r.s.checkTask(it.ID, d.fixRefs, true)` and the `packet ref auto-fixed` log for each `shifted` result), unhold (`delete(r.held, it.ID)`), hold (log `held:` only if not already held, then set `r.held`), block (`r.block(r.reload(it), Task{N: d.block}, d.blockNote)`). Return `d.job`.
3. Rewrite `staleGate(it Item, t Task) decision` without the `dry` parameter: classify with `r.s.checkTask(it.ID, t.N, false)`; set `fixRefs = t.N` if any result is `shifted`; no bad refs → `unhold: true`, no job. Bad refs → `label: "stale: " + reason` plus: hold mode → `hold: reason`; already refreshed → `block: t.N` with `blockNote: reason + " (still stale after refresh)"`; else `job` = the refresh action (same prio/label/fn as today).
4. In `nextAction` replace the stale call (scheduler.go:288) with: `d := r.staleGate(it, t)`; if `dry` and `d.label != ""` return `&action{label: d.label, it: it}`; if not dry, `if a := r.apply(it, d); a != nil || r.held[it.ID] != "" { return a }` and skip `apply` when dry. Otherwise fall through to the build action as before.

## Verify
- Add `TestApplyHoldsStaleItem` in `internal/factory/groom_test.go`: `r := newRunner(s, 2)`, `r.staleMode = "hold"`, `r.apply(it, decision{hold: "T1 packet stale: x"})` returns nil and `r.held[it.ID] == "T1 packet stale: x"`; then `r.apply(it, decision{unhold: true})` clears it.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~80 changed lines, scheduler.go plus the test. Log strings must stay byte-identical.
- Don't touch: the other nextAction branches (next task), jobs.go (`block` is called, not edited).

## Out of scope
- Removing `dry` from nextAction (T3).
