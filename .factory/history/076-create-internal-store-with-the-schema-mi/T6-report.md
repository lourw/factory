Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: `setStatusErr`, `taskErr`, `tasksErr`, `putDocErr` are now one-statement delegations to the embedded store (`s.Store.SetStatus/Task/Tasks/PutDoc`); duplicated bodies deleted (1 file, +6/−44). Signatures unchanged. Before deleting each body I diffed it against its store counterpart: SQL, error strings (`bad status '%s' (one of: %s)`, `no task T%d in %s`), unchanged-status → nil-with-no-event, and argument order all identical (`s.execErr`/`s.eventErr` in the old bodies are themselves delegations to `s.Exec`/`s.Event` from T5), so no divergence to report. `taskErr` and `tasksErr` fit on one line; `setStatusErr` and `putDocErr` are multi-line one-statement funcs (signatures exceed gofmt's ~52-col one-line threshold, same as T5's note). `meta`, `getDoc`, `mergedSinceErr`, `resetTasksErr`, helpers (`scanTask`, `taskCols`, `taskNErr`, `taskRe`, `statuses`) untouched.
## Tests
- No tests edited or added. `go test ./...` via the gate passes unchanged, including `TestReadyAndStatusTransitions` in `internal/factory/factory_test.go` (status-transition + task paths through these delegations).
## Follow-ups
- Next slice: `meta`/`getDoc`/`mergedSinceErr` delegation, then delete the now-dead factory-side helpers (scanTask/taskCols/taskNErr — taskNErr/scanTask/taskCols still referenced by remaining factory code paths until then) and the schema/migrations duplication.
