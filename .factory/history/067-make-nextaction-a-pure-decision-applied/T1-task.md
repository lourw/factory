## Goal
One pure helper lists todo tasks that have no task packet; both callers use it.

## Read first (only these; use the line ranges)
- `internal/factory/scheduler.go:252-260` (`nextAction`, starts at line 226): first copy of the scan (`var missing []string ... if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == ""`)
- `internal/factory/jobs.go:36-47` (`planJob`, starts at line 24): second copy (loops over `r.s.tasks(it)`)
- `internal/factory/groom_test.go:1-20`: test style (`newTestStore`, `addItem`, `s.exec` to insert tasks)

## Do
1. In `internal/factory/scheduler.go` (next to `nextAction`, line 226) add:
   ```go
   // missingPackets lists todo tasks without a task packet, as "T<n>".
   func missingPackets(s *Store, it Item, ts []Task) []string
   ```
   Body: loop over `ts`; for `t.Status == "todo" && s.getDoc("task", it.ID, t.N) == ""` append `fmt.Sprintf("T%d", t.N)`.
2. In `nextAction` replace the loop at `scheduler.go:252-257` with `missing := missingPackets(r.s, it, ts)`; keep the `if len(missing) > 0` block (258-260) unchanged.
3. In `planJob` replace the loop at `jobs.go:36-41` with `missing := missingPackets(r.s, it, r.s.tasks(it))`; keep the rest unchanged.

## Verify
- Add `TestMissingPackets` in `internal/factory/groom_test.go`: an item with tasks T1 (todo, packet via `s.putDoc("task", "x", it.ID, 1)`), T2 (todo, no packet), T3 (verified, no packet) → `missingPackets(s, it, s.tasks(it))` equals `[]string{"T2"}`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~30 changed lines across 3 files. Don't touch: other branches of nextAction or planJob.

## Out of scope
- The decision type (next tasks).
