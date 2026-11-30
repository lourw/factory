## Goal
Pin down what `nextAction(it, true)` returns for each state of an in-flight feature, without agents, worktrees or git.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:560-651`: `nextAction` (dry=true returns labels without side effects; needs-you returns label `"needs you: <reason>"`; a failed task with `Fixes >= 2` is treated as blocked and falls through to the rescope / needs-you path)
- `internal/factory/run.go:655-688`: `staleGate` (packets with no file refs pass in dry mode)
- `internal/factory/factory_test.go:462-471`: `newTestStore`, `addItem`
- `internal/factory/factory_test.go:473-500`: inserting tasks and docs with `s.exec` / `s.putDoc`

## Do
1. New file `internal/factory/next_action_test.go`, test `TestNextActionDry` as a table: each case has `name`, `status` (item status), `tasks []struct{ status string; fixes int; packet bool }`, `want` (label).
2. Per case: fresh `newTestStore(t)`, `addItem`, `UPDATE items SET status=?`, insert each task (`n` = index+1, `status`, `fixes`), `putDoc("task", "## Goal\nx\n", id, n)` when `packet`; `r := newRunner(s, 2)`; `a := r.nextAction(s.item(strconv.Itoa(id)), true)`; compare `a.label` (treat nil as `"-"`).
3. Cases (status building unless noted):
   - plan: one todo task without packet → `plan T1`
   - build: one todo task with packet → `build T1`
   - verify: T1 built → `verify T1`
   - fix: T1 failed, fixes 0 → `fix T1`
   - rescope (fixes exhausted): T1 failed, fixes 2 → `rescope` (the task counts as blocked and the item still has rescopes left)
   - judge from building: T1 verified, T2 verified → `judge`
   - judging status → `judge`
   - merging status → `merge`
   - no tasks → `needs you: no tasks`
4. After the loop, assert dry mode had no side effects for the rescope case: item status still `building` and T1 still `failed` in the DB (the `blocked` update runs only when dry is false).

## Verify
- `TestNextActionDry` in `internal/factory/next_action_test.go` passes (runs under `-short` too: no binary needed).
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~70 changed lines in 1 new file.
- Test-only change; don't touch `run.go`.
- Needs-you labels (`needs you: ...`) replaced park labels in ce7167c; keep needs-you cases in their own table rows so they are easy to update.

## Out of scope
- Non-dry transitions and stale-gate refresh/hold behaviour.
