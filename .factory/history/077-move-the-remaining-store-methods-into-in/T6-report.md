Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/store.go`: added error-returning row methods, SQL byte-identical to the moved queries — `ItemStatus(id)` (items section), `DocRef{Kind,N}` + `DocList(itemID)` (ORDER BY task_n, kind), `EventLog{TS,N,Kind,Msg}` + `RecentEvents(itemID,limit)` (ORDER BY id DESC LIMIT ?), and in the tasks section `MaxTaskN(itemID)` (COALESCE(max(n),0)) and `TaskAt(itemID,n)` via the package's existing `scanTask`/`taskCols`.
- `internal/factory/cmd_pm.go`: `requiresLine` uses `ItemStatus` with the same skip-on-error semantics; `showItem` docs list uses `DocList` and the events tail uses `RecentEvents` (same `events` limit passed through, `check(err)` where the queries had it); local `ev` struct deleted; printing/formatting lines untouched.
- `internal/factory/cmd_task.go`: `cmdTaskAdd` numbering is `max, err := s.MaxTaskN(it.ID)` + `check(err)`.
- `internal/factory/cmd_doc.go`: both `scanTask(s.db.QueryRow(...))` sites are now `s.Store.TaskAt(itemID, n)` keeping the existing `t, _ =` / `err == nil` missing-task tolerance.
- `internal/factory/store.go`: deleted the now-orphaned `taskCols` const and `scanTask` func (the cmd_doc.go sites were their only users; `scanner`/`scanItem` untouched).
## Tests
- `TestItemRowMethods` in `internal/factory/store_err_test.go`: proves `MaxTaskN` counts an inserted task row, `TaskAt` returns its title, `ItemStatus` returns the item's status, `DocList` lists a `putDocErr` doc, `RecentEvents` returns `eventErr` events newest-first, and every method returns a non-nil error after `s.db.Close()`.
- Full gate (format/lint/test/build) PASS; show/e2e-covering tests stayed green (plain `factory show` output unchanged).
## Follow-ups
- `cmd_pm.go`/`cmd_task.go`/`cmd_doc.go` now have zero `s.db` references; the remaining non-store.go `s.db` users are history.go and history_project.go, which T7's `TestOnlyStoreGoTouchesDB` waits on.
- Deleting factory's orphaned `scanTask`/`taskCols` wasn't spelled out in the packet but was forced by the cmd_doc.go move (leaving them would be dead code); no other users existed.
