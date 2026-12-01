## Goal
Move the last row queries in cmd_pm.go, cmd_task.go and cmd_doc.go into internal/store read methods so those files stop touching `s.db` (prep for AC3's layering test in T7).

## Read first (only these; use the line ranges)
- `internal/factory/cmd_pm.go:159-170`: per-required-item status lookup (best-effort, skip on miss).
- `internal/factory/cmd_pm.go:218-232` (`SELECT kind, task_n FROM docs ... ORDER BY task_n, kind`) and `:238-250` (`SELECT ts, task_n, kind, msg FROM events ... ORDER BY id DESC LIMIT ?`) in `showItem`.
- `internal/factory/cmd_task.go:25-35`: `SELECT COALESCE(max(n),0) FROM tasks WHERE item_id=?` (new task numbering).
- `internal/factory/cmd_doc.go:130-142` and `:360-375`: `scanTask(s.db.QueryRow("SELECT "+taskCols+" FROM tasks WHERE item_id=? AND n=?", ...))`.
- `internal/store/store.go:313-355` (`scanTask`, `taskNErr`, `Task`, `Tasks`): existing task row helpers to copy from — `taskCols`/`scanTask` already exist in package store.
- `internal/factory/store_err_test.go:30-48`: closed-db test style.

## Do
- Add to `internal/store/store.go` (items section) / a small `events.go` if cleaner — SQL byte-identical:
  - `ItemStatus(id int) (string, error)`.
  - `type DocRef struct { Kind string; N int }` and `DocList(itemID int) ([]DocRef, error)`.
  - `type EventLog struct { TS float64; N int; Kind, Msg string }` and `RecentEvents(itemID, limit int) ([]EventLog, error)`.
  - `MaxTaskN(itemID int) (int, error)`.
  - `TaskAt(itemID, n int) (Task, error)` — `SELECT <taskCols> FROM tasks WHERE item_id=? AND n=?` via the existing `scanTask`.
- `cmd_pm.go`: status loop uses `ItemStatus` keeping skip-on-error; docs list and events list use `DocList`/`RecentEvents` (the `events` limit value passes through unchanged); printing/formatting untouched.
- `cmd_task.go`: `max := s.MaxTaskN(...)` with `check(err)` where the old code had `check(...)`.
- `cmd_doc.go`: both `scanTask(s.db.QueryRow(...))` sites become `s.Store.TaskAt(itemID, n)` keeping the current `_ =`/`err == nil` handling exactly (both tolerate a missing task).

## Verify
- Add `TestItemRowMethods` in `internal/factory/store_err_test.go`: with `newTestStore(t)` + `addItem` + `s.exec` inserting a task row (copy a task INSERT from factory_test.go), assert `MaxTaskN` counts it, `TaskAt` returns its title, `ItemStatus` returns the item's status, `DocList` lists a `putDocErr` doc, `RecentEvents` lists an `eventErr` event newest-first; then `s.db.Close()` and assert each returns non-nil error.
- `factory test internal/factory/store_err_test.go` then the full gate; `factory show`-covering tests must stay green (plain output byte-identical).

## Constraints
- Expected size: ~110 changed lines across 4 files + test. Much bigger → stop and report.
- `factory show` plain output (docs list, events tail, requires line) must stay byte-identical.
- Don't touch: history.go, history_project.go, layering_test.go, cmd_gate.go, stale.go, store.go schema.

## Out of scope
- Adding `TestOnlyStoreGoTouchesDB` (T7, after history moves). Changing `showItem` layout or event limits.
