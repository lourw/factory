## Goal
Move history export/import row access (history.go, history_project.go) into internal/store, then add `TestOnlyStoreGoTouchesDB` to layering_test.go — after this task no non-test file in internal/factory other than store.go may reference `s.db` (AC3).

## Read first (only these; use the line ranges)
- `internal/factory/history.go:30-40` (`SELECT 1 FROM items WHERE id=?`), `:57-70` (`s.db.Begin()` + `txExec` closure; commit/rollback follow — read to ~line 110), `:180-230` (per-item agent_runs aggregate at 188, events-in-id-order at 192, docs-with-body at 223).
- `internal/factory/history_project.go:40-55` (`SELECT name, cmd, ord, known_failing FROM gate ...`) and `:95-110` (`SELECT count(*) FROM gate`).
- `internal/store/store.go:116-201` (how the store itself uses `*sql.Tx`) and `T5`'s `RunTotals` in `internal/store/stats.go` (reuse for history.go:188); `EventLog` added by T6.
- `internal/factory/layering_test.go`: test style to copy.
- `internal/factory/history_test.go`: existing import/export tests that must stay green.

## Do
- Add to internal/store (e.g. `history.go` in package store), SQL byte-identical:
  - `Tx(fn func(tx *sql.Tx) error) error` — Begin, run fn, Commit; Rollback on error; return the first error.
  - `HasItem(id int) (bool, error)`.
  - `EventsAll(itemID int) ([]EventLog, error)` — `SELECT COALESCE(ts,0), COALESCE(task_n,0), COALESCE(kind,''), COALESCE(msg,'') FROM events WHERE item_id=? ORDER BY id` (reuse T6's `EventLog`).
  - `type DocBody struct { N int; Kind, Body string }` and `DocsAll(itemID int) ([]DocBody, error)` — the docs-with-body query from history.go:223.
  - `type GateRowFull struct { Name, Cmd string; Ord int; KnownFailing bool }`, `GateRowsFull() ([]GateRowFull, error)` (the ord-including gate query) and `GateCount() (int, error)`.
- `history.go`: use `s.Store.HasItem`; wrap the import block in `s.Store.Tx(func(tx *sql.Tx) error { ... })` (txExec becomes `tx.Exec` with the same accumulate-then-return-error behavior); the item aggregate becomes `RunTotals`; events/docs reads become `EventsAll`/`DocsAll`. Exported/imported history JSON output must not change.
- `history_project.go`: use `GateRowsFull` and `GateCount`; writing/format unchanged.
- `internal/factory/layering_test.go`: add `TestOnlyStoreGoTouchesDB` — `os.ReadDir(".")` over internal/factory; for each `*.go` file that is NOT `store.go` and NOT `*_test.go`, fail (listing the file) if its contents contain `s.db`. Comment that test files are exempt (fixtures may poke the DB directly).

## Verify
- `TestOnlyStoreGoTouchesDB` (added above) passes — that is the AC3 check.
- Existing `internal/factory/history_test.go` passes unchanged (`factory test internal/factory/history_test.go`): round-trip import/export counts and stats lines identical.
- Full gate after.

## Constraints
- Expected size: ~120 changed lines across 4 files + test. Much bigger → stop and report; if some `s.db` use outside store.go remains that earlier tasks missed, list it in your report rather than expanding silently.
- `factory history export/import`, `show` and stats plain output byte-identical.
- Don't touch: cmd_gate.go, stale.go, cmd_pm.go, cmd_doc.go, cmd_task.go, store.go schema/migrations.

## Out of scope
- Rewriting `*_test.go` files to stop using `s.db` (exempt by design). Changing the history file format or the transaction's statements.
