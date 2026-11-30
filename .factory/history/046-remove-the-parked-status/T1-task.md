## Goal
`parked` disappears from the status model. Existing parked rows become ready, and `set --status ready` resumes needs-you items.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:46-60`: `statuses`, `openStatuses`, the `nextStep` map (`"parked": ...`)
- `internal/factory/store.go:177-198`: `migrate` (add the parked → ready UPDATEs after the column loop, idempotent)
- `internal/factory/store.go:665-670`: `park` (delete it)
- `internal/factory/history.go:39-68`: history import picks `status` (39-42) and inserts the item and its task rows (62-68) — map `parked` → `ready` and reset blocked/failed tasks the same way
- `internal/factory/cmd_human.go:396-418`: `cmdSet` status branch
- `internal/factory/cmd_human.go:207-241`, `internal/factory/cmd_pm.go:185-187`: show the reason when `ParkReason != ""`, whatever the status
- `internal/factory/ui.go:22-25`: status colours; `internal/factory/stale.go:294` and `internal/factory/cmd_human.go:501` status lists; `internal/factory/main.go:147` help text for `set`

## Do
1. Remove `parked` from `statuses`, `openStatuses`, `nextStep`, the ui colour map and both status lists.
2. migrate: `UPDATE tasks SET status='todo', fixes=0, note='' WHERE status IN ('blocked','failed') AND item_id IN (SELECT id FROM items WHERE status='parked')`, then `UPDATE items SET status='ready', park_reason='' WHERE status='parked'`.
3. History import: same mapping for an item whose status is `parked` — insert it as `ready` with an empty park_reason, and map its inserted task rows the same way (blocked/failed → `todo`, fixes 0, note '').
4. cmdSet: delete both `parked` branches. When `st == "ready"` and the item's ParkReason starts with `needs you:`: reset blocked/failed tasks (as above), `UPDATE items SET park_reason='', rescopes=0`, `setStatus(it, "ready", "resumed")`.
5. Delete `Store.park`. Fix compile errors from callers (there should be none outside cmdSet after item 045).
6. boardLine, renderBoardStyled and showItem: print the reason whenever `it.ParkReason != ""` (drop the `it.Status == "parked"` condition).
7. main.go `set` help (line 147): drop "(parked → --status ready resumes it)" and add "(a needs-you item: --status ready resumes it)".

## Verify
- Add `TestMigrateParkedToReady` in `internal/factory/factory_test.go`: insert an item with `status='parked'`, park_reason `x`, and task T1 `blocked` with fixes 2 → `s.migrate()` → item `ready`, reason empty, T1 `todo` with fixes 0.
- Add `TestSetReadyResumesNeedsYou` in `internal/factory/groom_test.go`: `s.needsYou(it, "y")` and a blocked T1 → call cmdSet with Args for `--status ready` → item ready, note empty, rescopes 0, T1 todo. Build the Args with `parseArgs([]string{strconv.Itoa(it.ID), "--status", "ready"}, commands["set"].bools...)` (the pattern in `history_cmd_test.go:15`); `cmdSet` opens its own store via `cur()` → `findRoot()` → cwd, so create the store as `root := t.TempDir(); s := openStore(root, true)` (the pattern in `land_test.go:47`) and `t.Chdir(root)` before the call so both open the same db.
- Update tests that reference `parked` (`rg -n parked internal/factory/*_test.go`).
- `factory gate`.

## Constraints
- ~80 lines. Don't touch git.go gc or the run summary (T2).
