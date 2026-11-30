Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: replaced every `r.s.park(...)` call site.
  - `startFeature`: worktree-create and setup failures → `r.s.needsYou` (logs "needs you").
  - `nextAction`: local `park` closure renamed to `needsYou`, dry label `"needs you: " + reason`, calls `r.s.needsYou` + `"%s needs you: %s"` log; both callers ("no tasks", "no runnable task (dependency cycle?)") updated.
  - `staleGate`: "still stale after refresh" → `r.block(r.reload(it), t, reason+" (still stale after refresh)")` (block logs its own line, old park log dropped).
  - `refreshJob`: DECISION `park`/`needs-human` → `r.block(r.reload(it), t, ...)` so the task gets rescoped.
  - `planJob`: DECISION `park`/`needs-human` and missing-packets → `needsYou`; reasons kept.
  - `judgeJob`: `case "park", "needs-human"` merged; tasks-added-but-none and no-DECISION → `needsYou`.
  - `mergeJob`: merge-factory failure, unresolved conflict, squash-merge and squash-commit failures → `needsYou`; `merge --abort` / `reset --hard` cleanup untouched.
- `internal/factory/integration.go`: `gateFailedAfterMerge` existing integration task → `needsYou`; comment updated ("the item needs you").
- `Store.park` itself left in place (cmd_human.go manual park still uses it).
## Tests
- `TestNoParkInRunner` in `internal/factory/run_test.go`: reads run.go and integration.go and fails if either contains `.park(`; proves no runner path parks any more.
- `factory test internal/factory/run_test.go`: PASS. `factory gate --item 45 --task 1`: PASS (format, lint, test, build).
## Follow-ups
- `rg -n 's\.park\(' internal/factory/` now only shows `cmd_human.go:410` (manual, kept per packet) and `factory_test.go:463` (direct Store test) — next item can remove `Store.park` once cmd_human moves off it.
- Decision the packet didn't dictate: dropped the now-duplicate `r.log` line at the two `r.block` sites since `block` already logs "T%d blocked: %s".
