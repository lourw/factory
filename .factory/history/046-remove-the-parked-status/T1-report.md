Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: dropped `parked` from `statuses`/`openStatuses`/`nextStep`; `migrate()` now resets blocked/failed tasks of parked items (todo, fixes 0, note '') and moves them to `ready` with park_reason cleared (idempotent, runs on every open); deleted `Store.park`
- `internal/factory/history.go`: history import maps a `parked` item to `ready` with empty park_reason and resets its inserted blocked/failed task rows the same way
- `internal/factory/cmd_human.go`: cmdSet lost both `parked` branches; `--status ready` on a `needs you:` item now resets blocked/failed tasks (fixes 0, note ''), clears the note, zeroes rescopes and logs "resumed"; boardLine/renderBoardStyled print the note whenever `ParkReason != ""`; stale report list no longer mentions parked
- `internal/factory/cmd_pm.go`: showItem prints the note whenever `ParkReason != ""` (label changed "parked:" → "note:", since the status is gone)
- `internal/factory/ui.go`: removed parked from `statusStyles` (log-word colours kept — they colour log text, not statuses)
- `internal/factory/stale.go`, `internal/factory/main.go`: dropped parked from the status list / `set` help now reads "(a needs-you item: --status ready resumes it)"
- tests: `ui_test.go` styled-status assertions switched parked→building; `groom_test.go` parked→merged in the feature-limit test; removed the `s.park` block from `TestReadyAndStatusTransitions`
## Tests
- `TestMigrateParkedToReady` in `factory_test.go`: parked item + blocked/failed tasks → migrate → ready, note empty, tasks todo/fixes 0/note empty (saw it fail pre-implementation)
- `TestSetReadyResumesNeedsYou` in `groom_test.go`: needs-you backlog item with blocked T1 → `cmdSet --status ready` → ready, note empty, rescopes 0, T1 todo (saw it fail pre-implementation)
- `factory test internal/factory/factory_test.go` (whole package) and `factory gate --item 46 --task 1`: all pass
## Follow-ups
- `waitingNote` (store.go) still branches on `status == "parked"` and `requires_test.go:71` still pokes a parked row directly — unreachable in production after migrate; removal wasn't in the packet, so left (test still passes)
- `cmd_retro.go:87` still labels notes "parked:" on merged items
- Left for T2 per the packet: run summary parked section (run.go:1428), git.go gc/parked-path branches, `clean --parked` flow, and the parked assertions in test/e2e/run.sh
