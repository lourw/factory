## Problem
After the error and decoupling slices, store.go only reads and writes rows, but it still lives in internal/factory next to commands, git and UI code, so nothing stops those layers leaking back in. This slice creates package `factory/internal/store` holding the database layer (schema, migrations, items, tasks, events, docs, meta), with every method returning errors. internal/factory keeps its `Store` type as a thin wrapper that embeds `*store.Store`, so the factory-side methods and the exiting wrappers in cmd_must.go keep working.

## Acceptance criteria
- **AC1**: `store.Open(root, create)` returns a `*store.Store` with the schema migrated; `Item`, `Items`, `ItemsWithStatus`, `Task`, `Tasks`, `SetStatus`, `Event`, `GetDoc`, `PutDoc`, `Meta`, `SetMeta` and `Exec` are exported and return errors; tests in `internal/store/store_test.go` cover open, insert/lookup of an item and a task, and the `no item '999'` error
- **AC2**: `factory.Store` embeds `*store.Store` (`type Item = store.Item`, `type Task = store.Task`), store.go's `Err` methods delegate to the embedded methods, and `go test ./...` passes without editing existing factory tests
- **AC3**: `TestStorePackageLayering` fails if any non-test file in internal/store imports `factory/internal/gitx`, `factory/internal/tui` or `os/exec`, or calls `os.Exit`; it passes

## Out of scope
- Store methods defined outside store.go (cmd_gate.go, stale.go, cmd_doc.go, git.go): next slice.
- Removing the cmd_must.go wrappers.

## Assumptions
- Requires "Take git calls and UI copy out of store.go" merged.
- Embedding keeps call sites unchanged: factory keeps `db *sql.DB` and `root string` fields pointing at the same connection, so the many `s.db.QueryRow` uses in factory still compile; later slices move those queries into the store package.
- Quick-mode item: the overseer writes the packets when its turn comes (the line refs above will have moved by then).
