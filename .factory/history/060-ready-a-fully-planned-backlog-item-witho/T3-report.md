Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `readyPlanned(dry bool)` right after `readyWithoutPlanning` — early-returns when `plan_backlog` is `off`; loops backlog items skipping `ParkReason != ""`, `r.groomed[id]` and items in `r.running`; when `readyWithoutPlanning(it, dry)` succeeds it sets `r.groomed[it.ID] = true` and, in dry mode, prints `  %s backlog   would ready (no planning)`. `activate` now calls `r.readyPlanned(false)` as its first statement (so items readied here start in the same pass), and `dryRun` calls `r.readyPlanned(true)` just before the ready-status loop / groom-candidate line. `groomCandidate` and `groomJob` untouched.
- `internal/factory/groom_test.go`: added `TestDryRunReadiesPlannedBacklog`.
## Tests
- `TestDryRunReadiesPlannedBacklog` in `internal/factory/groom_test.go`: an item with ACs + a todo task with a packet prints `would ready (no planning)` on its `tag(it)` line, a second spec-less item still prints `would plan`, and the first item's status is still `backlog` after the dry run (nothing changed). Failed before the change, passes after.
- `factory test internal/factory/groom_test.go`: PASS. `factory gate --item 60 --task 3`: PASS.
## Follow-ups
- Out of scope, not done: board / `factory show` changes.
- Decisions the packet didn't dictate: the `r.running` check uses the same `_, busy := r.running[it.ID]` lookup as `groomCandidate` (main-goroutine map, no lock); an item that fails `readyWithoutPlanning` is left unmarked so a later `activate` pass can ready it once its packet appears — the spec/requires move is idempotent because the "Requires item" line is gone after the first write.
- Non-dry `readyPlanned` is only reached through `activate` (the run loop, run.go:263), which is where AC2's status event `ready (readied without planning)` now originates; no separate scheduler hook was added.
