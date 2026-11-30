Status: done
Gate: PASS (format, lint, test, build)

## Changed
- `internal/factory/store.go`: added `lastEvent(itemID int, kind string) (msg string, n int)` right after `event` — one query returning the newest message of that kind plus the total count, per the packet's SQL.
- `internal/factory/run.go`: in `groomJob`, after the ready branch and before building `note`: when the overseer returned ready but `readyProblems` fails and no `groom-rejected` event exists yet, record `event(it.ID, "groom-rejected", strings.Join(pr, "; "), 0)`, log "plan incomplete, retrying next run: ...", and return without touching `park_reason`. A second such failure falls through to the existing planner note. Doc comment updated to describe the one retry.
- `internal/factory/cmd_doc.go`: `briefGroom` now checks `s.lastEvent(id, "groom-rejected")`; when events exist it adds a `## Previous attempt` section (right after Tasks) quoting the problems and saying "Fix these first." Empty string when none; `joinParts` drops it.
- `internal/factory/groom_test.go`: added `TestGroomJobRetriesIncompletePlanOnce` (+ `path/filepath` import).

## Tests
- `TestGroomJobRetriesIncompletePlanOnce` in `internal/factory/groom_test.go`: with `FACTORY_AGENT_CMD` always returning `DECISION: ready` and an item with no spec, proves the first `groomJob` leaves status `backlog` and `park_reason` empty, records exactly one `groom-rejected` event containing "no spec", and makes `briefGroom` show `Previous attempt` with the problems; a second `groomJob` sets a `planner:` note.
- `factory test internal/factory/groom_test.go`: PASS. `factory gate --item 53 --task 2`: PASS (format, lint, test, build).

## Follow-ups
- `groom-rejected` events are never cleared (e.g. on `factory set --replan`), so an item that was manually replanned would skip straight to a sticky note on its next failed-ready groom. Explicitly out of scope per the packet.
- The retry branch re-checks `firstWord(out["DECISION"]) == "ready" && len(pr) > 0` as an independent guard after the ready-return, exactly as the packet specified; the needs-human path is untouched.
