Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: migrate adds `items.rescopes` (INTEGER DEFAULT 0); `Item.Rescopes int` field; `itemCols` appends `COALESCE(rescopes,0)` and `scanItem` appends `&it.Rescopes` (same trailing position); new `needsYou(it, reason)` helper — `parkWorktree`, `UPDATE items SET park_reason='needs you: <reason>', slot=0`, `setStatus(it, "backlog", ...)`; `nextFor` backlog block handles a `needs you:` ParkReason beside the `planner:` branch with "needs you: <reason>; inspect the worktree (`factory show N`), then `factory set N --replan`" (the `ready`/`waitingNote` block untouched).
- `internal/factory/git.go`: `featureWorktree` also returns `parkedPath` for `Slot == 0 && Status == "backlog" && ParkReason` starting `needs you:` (keeps the worktree reachable after the slot is freed).
- `internal/factory/cmd_human.go`: `clearPlannerNote` also resets `rescopes=0` so `--replan` grants a fresh rescope budget.
- `internal/factory/groom_test.go`: added `TestNeedsYou`.
## Tests
- `TestNeedsYou` in `internal/factory/groom_test.go`: building item with slot 0 and rescopes=2 → `needsYou(it, "x")` lands in backlog with ParkReason `needs you: x` and slot 0; `groomCandidate()` skips it; `nextFor` contains the note; `clearPlannerNote` clears both the note and Rescopes. Written first and seen failing (build failure: undefined helper/columns), then passing.
- `factory test internal/factory/groom_test.go`: PASS. `factory gate --item 44 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- `needsYou` has no production caller yet — the rescope-job wiring (2-rescope cap, needs-human / blocked-task decisions from the rescope brief's DECISION line) belongs to the later run.go task of this item.
