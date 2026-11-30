## Goal
When the overseer says ready but `readyProblems` fails, record the problems as an event, leave the item groomable for the next run, and show the problems in the next groom brief. Only a second failure becomes a sticky planner note.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:950-973` (`groomJob`): current ready / note logic
- `internal/factory/store.go:385-387` (`event`): event insert
- `internal/factory/cmd_doc.go:622-660` (`briefGroom`): where to add a section
- `internal/factory/factory_test.go:425-434` (`newTestStore`, `addItem`) and `internal/factory/run.go:90-102` (`newRunner`): test helpers
- `internal/factory/backend.go:15-18`: `FACTORY_AGENT_CMD` overrides the agent command (tests use it)

## Do
1. store.go, after `event`, add:
   ```go
   // lastEvent returns the newest message of kind for an item and how many such events exist.
   func (s *Store) lastEvent(itemID int, kind string) (msg string, n int)
   ```
   One query: `SELECT COUNT(*), COALESCE((SELECT msg FROM events WHERE item_id=? AND kind=? ORDER BY id DESC LIMIT 1),'') FROM events WHERE item_id=? AND kind=?`.
2. `groomJob`, after the existing ready branch returns and before building `note`: if `firstWord(out["DECISION"]) == "ready" && len(pr) > 0`, and `_, n := r.s.lastEvent(it.ID, "groom-rejected"); n == 0`: `r.s.event(it.ID, "groom-rejected", strings.Join(pr, "; "), 0)`, `r.log("%s plan incomplete, retrying next run: %s", tag(it), strings.Join(pr, "; "))`, return (no `park_reason` update). Otherwise fall through to the planner note as today.
3. `briefGroom`: if `msg, n := s.lastEvent(id, "groom-rejected"); n > 0`, add (right after the Tasks section) `section("Previous attempt", "A previous planning run returned ready but `factory ready` failed with: "+msg+"\nFix these first.")`.
4. Update the `groomJob` doc comment to describe the one retry.

## Verify
- Add test `TestGroomJobRetriesIncompletePlanOnce` in `internal/factory/groom_test.go`:
  - `s := newTestStore(t)`; `os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755)`; `t.Setenv("FACTORY_AGENT_CMD", "printf 'DECISION: ready\\nREASON: ok\\n'")`; item with no spec (so readyProblems fails); `r := newRunner(s, 1)`; `r.factoryWT = t.TempDir()`.
  - `r.groomJob(it)` → reload: `ParkReason == ""`, `status == "backlog"`, `s.lastEvent(id, "groom-rejected")` n == 1, and `briefGroom(s, it)` contains `Previous attempt` and `no spec`.
  - `r.groomJob(it)` again → `ParkReason` starts with `planner:`.
- `factory test internal/factory/groom_test.go`, then `factory gate`.

## Constraints
- Expected size: ~45 changed lines across 4 files.
- Don't touch: `groomCandidate`, `summary`, the needs-human path.

## Out of scope
- Clearing `groom-rejected` events on `factory set --replan`.
