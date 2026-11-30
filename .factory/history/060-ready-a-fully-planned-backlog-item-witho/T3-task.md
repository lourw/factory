## Goal
The scheduler readies complete backlog items before it considers a groom job, and `--dry-run` shows them.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:366-377` (`activate`)
- `internal/factory/run.go:715-762` (`dryRun`, `groomCandidate`): `groomCandidate` skips `r.groomed[id]` items
- `internal/factory/ui_test.go:23-45` (`captureStdout`)
- `readyWithoutPlanning` from T2 (run.go, after `groomCandidate`)

## Do
1. Add to run.go next to `readyWithoutPlanning`:
   ```go
   // readyPlanned readies every backlog item whose plan is complete (readyWithoutPlanning), or
   // when dry prints them. Either way it marks them groomed so groomCandidate skips them.
   func (r *runner) readyPlanned(dry bool)
   ```
   Return early if `r.s.cfg("plan_backlog", "on") == "off"`. Loop `r.s.itemsWithStatus([]string{"backlog"})`, skip items with `ParkReason != ""`, `r.groomed[id]`, or in `r.running`. If `r.readyWithoutPlanning(it, dry)`: `r.groomed[it.ID] = true`; when dry `fmt.Printf("  %s backlog   would ready (no planning)\n", tag(it))`.
2. `activate`: call `r.readyPlanned(false)` first, so items readied here start in the same pass (avoids the run loop exiting with nothing running).
3. `dryRun`: call `r.readyPlanned(true)` right before the `for _, it := range r.s.itemsWithStatus([]string{"ready"})` loop.

## Verify
- Add test `TestDryRunReadiesPlannedBacklog` in `internal/factory/groom_test.go`: item with spec `"## Acceptance criteria\n- **AC1**: x"`, todo task T1 covering AC1 with a packet doc; a second item with no spec. `out := captureStdout(t, func() { newRunner(s, 1).dryRun() })`: contains `would ready (no planning)` on the first item's line (`tag(it)`), contains `would plan` for the second item, and the first item's status is still `backlog` afterwards.
- `factory test internal/factory/groom_test.go`, then `factory gate`.

## Constraints
- Expected size: ~35 changed lines across 2 files.
- Don't change `groomCandidate` or `groomJob`.

## Out of scope
- Board or `factory show` changes.
