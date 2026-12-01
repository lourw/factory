Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/decision.go` (new): added the `decision` struct and `(r *runner) apply(it, d)`. apply performs, in order, exactly what the old inline code did per field: reset (gitRun reset/clean on featureWorktree, clear rerun_from, `rerun: worktree reset to` log with `rf[:min(8,len(rf))]`), judging (`setStatus(...,"judging","all tasks verified")` then `it = r.reload(it)`), fixRefs (`checkTask(...,true)` + `packet ref auto-fixed` log per shifted result), unhold (`delete(r.held, ...)`), hold (log `held:` only if not already held, then set), block (`r.block(r.reload(it), Task{N:d.block}, d.blockNote)`); returns `d.job`.
- `internal/factory/scheduler.go`: rewrote `staleGate(it, t) decision` — dropped the `dry` param, classifies with `checkTask(...,false)`, pure (no effects). Sets `fixRefs=t.N` if any result shifted; no bad refs → `unhold`; bad refs → `label="stale: "+reason` plus hold mode → `hold`; already-refreshed → `block`/`blockNote`; else `job` = refresh action (same prio/label/fn). In `nextAction`, replaced the stale call with `d := r.staleGate(it, t)`; dry path returns `&action{label: d.label, it}` when `d.label != ""`, live path applies via `r.apply(it, d)` with the same `a != nil || r.held[it.ID] != ""` guard, then falls through to the build action unchanged.
- `internal/factory/groom_test.go`: added `TestApplyHoldsStaleItem`.

Note on placement: the packet said to add the struct + apply in scheduler.go, but scheduler.go's baseline is 375 lines and `TestRunnerFilesStaySmall` caps it at 400, so ~49 lines of new code cannot fit there. I moved the two declarations to a new focused file `decision.go` in the same package (the layout test only bounds the 7 named files; new files are unconstrained). staleGate stays in scheduler.go. scheduler.go is now 379 lines.
## Tests
- `TestApplyHoldsStaleItem` in `internal/factory/groom_test.go`: proves `r.apply(it, decision{hold: "T1 packet stale: x"})` returns nil and sets `r.held[it.ID]`, and `r.apply(it, decision{unhold: true})` clears it.
## Follow-ups
- Out of scope (T3): removing `dry` from nextAction. The `reset` and `judging` decision fields are implemented in apply but not yet produced by nextAction (still handled inline); they exist now for T3 to wire up.
- Decision the packet didn't dictate: relocating `decision`/`apply` to `decision.go` to respect the 400-line layout gate. Functionally equivalent; AC2 does not pin the file.
