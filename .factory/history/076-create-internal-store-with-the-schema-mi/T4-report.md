Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/store.go`: added `statuses` list and `taskRe` regex (identical to internal/factory), unexported `taskCols`/`scanTask`/`taskNErr` copied verbatim, and exported `Task`, `Tasks`, `SetStatus`, `GetDoc`, `PutDoc` — error-returning copies of taskErr/tasksErr/setStatusErr/getDoc/putDocErr with byte-identical SQL and error strings; SetStatus uses `s.Exec`/`s.Event`; GetDoc maps sql.ErrNoRows to ("", nil) and propagates other scan errors. Also added the small `fid` helper (`%03d`) needed by Task's `no task T%d in %s` message (the packet's add-list omitted it but the byte-identical error requires it).
- `internal/store/store_test.go`: added `TestTasksSetStatusAndDocs`.
## Tests
- `TestTasksSetStatusAndDocs` in `internal/store/store_test.go`: proves Tasks lists the inserted task, Task resolves "T1" and "1" and errors with `no task T7 in 001`, SetStatus updates status and writes one `status`/`ready (why)` event, unchanged status is a nil no-op (still 1 event row), invalid status errors with "bad status", PutDoc+GetDoc round-trips "BODY", and GetDoc of a missing doc returns ("", nil).
- `factory test internal/store/store_test.go`: PASS (failed first with undefined methods, as expected).
## Follow-ups
- `fid` was added to package store (unexported) since internal/factory's is unexported and the error string must stay byte-identical; T2/T5 embedding can reuse or collapse it.
- `contains` is now used again (by SetStatus), resolving T1's unused-helper note.
- internal/factory untouched, as required.
