## Goal
A single helper for "a human must look at this": free the slot, keep the worktree, put the item in backlog with a `needs you:` note that the board and backlog planning already respect.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:176-187`: `migrate` column list (add `{"items", "rescopes", "INTEGER DEFAULT 0"}` to the tuples at 177-182)
- `internal/factory/store.go:72-77`: `Item` struct (add `Rescopes int`)
- `internal/factory/store.go:280-289`: `itemCols` + `scanItem` (append `COALESCE(rescopes,0)` at the end of `itemCols` and `&it.Rescopes` at the end of the `Scan` list; every items select goes through these two)
- `internal/factory/store.go:659-664`: `park` (copy the shape)
- `internal/factory/store.go:505-527`: `nextFor` — note it now starts with a `ready`/`waitingNote` block (507-511); the `planner:` branch to sit beside is at 513-516
- `internal/factory/git.go:56-88`: `parkedPath` (56-58), `featureWorktree` (60-70), `parkWorktree` (72-88)
- `internal/factory/cmd_human.go:391-394`: `clearPlannerNote`
- `internal/factory/groom_test.go:10-43`: tests to copy (`TestSetReplanClearsNote` 10-18, `TestGroomCandidate` 20-43)

## Do
1. Schema: migrate column `rescopes`, Item field `Rescopes`, append it to the end of `itemCols` and to the end of `scanItem`'s Scan list (same position in both).
2. Add to store.go:
   ```go
   // needsYou frees an item's slot (worktree kept, see parkWorktree) and puts it back in
   // backlog with a "needs you:" note; backlog planning skips it until the note is cleared.
   func (s *Store) needsYou(it Item, reason string)
   ```
   `parkWorktree(s, it)`, `UPDATE items SET park_reason=?, slot=0 WHERE id=?` with `"needs you: "+reason`, `s.setStatus(it, "backlog", "needs you: "+reason)`.
3. `featureWorktree` (git.go): also return `parkedPath` when `it.Slot == 0 && it.Status == "backlog" && strings.HasPrefix(it.ParkReason, "needs you:")` (git.go already imports `strings`).
4. `nextFor`: in the `backlog` block, handle a `needs you:` prefix like `planner:` (store.go:513-516): `"needs you: <reason>; inspect the worktree (`factory show N`), then `factory set N --replan`"`. Leave the new `ready`/`waitingNote` block at 507-511 untouched.
5. `clearPlannerNote`: also reset `rescopes=0` (so `--replan` gives the item a fresh rescope budget).

## Verify
- Add `TestNeedsYou` in `internal/factory/groom_test.go`: an item in `building` with slot 0 → `s.needsYou(it, "x")` → status `backlog`, ParkReason `needs you: x`, `newRunner(s,1).groomCandidate()` skips it (groomCandidate skips any backlog item with non-empty ParkReason, run.go:639-642), `nextFor(s, it)` contains `needs you: x`; after `clearPlannerNote` both the note and Rescopes are cleared.
- `factory gate`.

## Constraints
- ~50 lines. Don't remove `park` or the `parked` status (later item).
