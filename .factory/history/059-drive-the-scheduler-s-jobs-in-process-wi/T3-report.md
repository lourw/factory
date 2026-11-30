Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/next_action_test.go` (new, 92 lines): `TestNextActionDry`, a table over
  `nextAction(it, true)` — no agents, worktrees or git. Each case: `newTestStore`, `addItem`,
  `UPDATE items SET status=?`, insert tasks (`n`=index+1, title, status, fixes) and
  `putDoc("task","## Goal\nx\n",id,n)` when the case has a packet, then `newRunner(s,2)` and
  `r.nextAction(s.item(id), true)`; compares `a.label` with nil rendered as `"-"`.
  Cases: plan (todo, no packet) → `plan T1`; build (todo + packet) → `build T1`;
  verify (built) → `verify T1`; fix (failed, fixes 0) → `fix T1`; rescope (failed, fixes 2 →
  counts as blocked, rescopes left) → `rescope`; judge from building (both verified) → `judge`;
  judging → `judge`; merging → `merge`; needs-you row: no tasks → `needs you: no tasks`.
  The needs-you case is its own row per the packet so it is easy to update.
  No non-test code touched; `run.go` unchanged.

## Tests
- `TestNextActionDry` in `internal/factory/next_action_test.go`: proves the dry-run labels for the
  plan/build/verify/fix/rescope/judge/merge and needs-you branches, and (asserted after the loop
  on the rescope case's store) that dry mode has no side effects: item status still `building`
  and T1 still `failed` in the DB, i.e. the `status='blocked'` update at run.go:596 only runs
  when dry is false.
- `factory test internal/factory/next_action_test.go`: PASS. Runs under `-short` (no binary or
  stub agent needed, unlike `newRunRepo`).
- `factory gate --item 59 --task 3`: PASS on the first attempt (format, lint, test, build).

## Follow-ups
- AC2's "park" branch is covered by the `needs you: ...` label: ce7167c replaced park labels with
  needs-you labels, so there is no separate `park` label left to assert.
- `tasks.title` has no SQL default and `scanTask` scans it into a string, so an `INSERT` without a
  title makes `s.tasks` die (NULL → string). The packet's insert recipe omitted `title`; I added
  `title='t'`. Worth adding to the packet's helper snippet so other tests don't hit it.
- `factory test internal/factory` cannot work: the `test_focused` command expands `{}` through
  `$(dirname {})`, so both `internal/factory` and `internal/factory/` become `./internal` and fail
  setup ("FAIL ./internal [setup failed]"), even though the package itself is fine. Use a file
  path (`factory test internal/factory/next_action_test.go`) or fix the expansion to keep the last
  path element when the argument has no extension. Same finding as T1's note.
- Out of scope, not done: non-dry transitions, and `staleGate` refresh/hold behaviour (the build
  case only exercises the pass-through: a packet with no file refs has no bad refs in dry mode).
