## Problem
After items 043-045, `factory run` never parks an item. Instead it retries, rescopes, or sends the item back to backlog with a "needs you" note. The `parked` status still exists in the store, the CLI (`set --status parked`, `clean --parked`), the board, the run summary and the docs. Remove it, and move any items still parked back to `ready`.

## Acceptance criteria
- **AC1**: `parked` is not a valid item status: `factory set <id> --status parked` is rejected, and opening a database with parked items moves each one to `ready` with its blocked/failed tasks reset to `todo` (fix rounds 0) and its note cleared; importing history with a `parked` item does the same
- **AC2**: `factory set <id> --status ready` on a backlog item with a `needs you:` note clears the note, resets blocked/failed tasks to `todo` with fix rounds and rescopes at 0, and the next `factory run` reuses the item's kept worktree
- **AC3**: `factory clean --needs-you` replaces `--parked` (it removes the kept worktrees of needs-you items, keeping their branches), and the run summary lists needs-you items with their reasons instead of a `parked (N)` section

## Out of scope
- Renaming the `park_reason` column or the `parked-NNN-slug` worktree directory (internal names stay).

## Assumptions
- Builds on `Store.needsYou` and `items.rescopes` (044) and on no runner code calling `Store.park` any more (045).
- Item 040 also edits skills/factory-feature/SKILL.md; refresh T3 if it merges first.
