Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/scheduler.go`: `nextAction(it Item) decision` — dropped the `dry` flag; every branch now fills a decision (job + `label = job.label`, park reasons, reset) instead of acting; deleted the `needsYou` closure; nextAction no longer calls needsYou/exec/setStatus/gitRun/log. Pending `rerun_from` sets `d.reset` and every later return carries it; all-verified returns `judging` + `judge` job (no recursion); failed with Fixes>=2 sets `d.block` (empty note) and keeps deciding; stale branch merges `staleGate` and returns when `sd.label != ""` (intentionally fixes the old bug where a still-stale block fell through and also returned a build job). `launch` applies: `if a := r.apply(it, r.nextAction(it)); a != nil { acts = append(acts, *a) }`.
- `internal/factory/decision.go`: added `park string` field; `apply` parks via `r.s.needsYou(it, d.park)` + `needs you:` log when set, and `d.block` with an empty `blockNote` now does today's plain `UPDATE tasks SET status='blocked'` (only a noted block goes through `r.block`).
- `internal/factory/runner.go`: `dryRun` calls `r.nextAction(it)` and prints `d.label`, `-` when empty (output byte-identical).
- `internal/factory/run_test.go`, `internal/factory/next_action_test.go`: call sites moved to the new signature; same label assertions.
## Tests
- `TestNextActionIsPure` in `internal/factory/groom_test.go`: building item with `rerun_from='abc'` and T1 verified — after `nextAction` the item is still `building`, `rerun_from` still `abc`, and the decision says reset=abc + judging with label `judge`.
- `TestApplyMovesToJudging` in `internal/factory/groom_test.go`: same item without `rerun_from` — `apply(it, nextAction(it))` moves the item to `judging` and returns the `judge` job.
## Follow-ups
- Corner case not covered by the packet: if fixes>=2 blocks task A and staleGate blocks task B in the same pass, a blind copy of `sd.block` would drop A's block; I overwrite only when `sd.block != 0` so both blocks survive (matches old live behavior where the DB update was immediate).
- The judge job closure captures the pre-judging item snapshot; safe because `judgeJob` reloads internally (jobs.go), as the packet's caveat allows.
