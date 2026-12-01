Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: `itemErr`, `itemsErr`, `itemsWithStatusErr`, `eventErr`, `execErr`, `setMetaErr` are now one-statement delegations to the embedded store (`s.Store.Item/Items/ItemsWithStatus/Event/Exec/SetMeta`); duplicated bodies deleted (1 file, +6/−35). Signatures unchanged; no error strings involved (the store-package bodies these delegate to are byte-identical to the deleted ones). `setStatusErr`, `taskErr`, `tasksErr`, `putDocErr`, `meta`, `getDoc` and all helpers untouched.
- Formatting note: the packet's example shows all six as one-liners, but gofmt expands a single-line function body when the signature exceeds the printer's one-line threshold (~52 cols), so `execErr`, `itemsErr`, `itemsWithStatusErr` and `eventErr` are written as one-statement multi-line funcs; `setMetaErr` and `itemErr` (49-col signatures) stay one-line. The first gate run failed `format` on this repo-specific gofmt rule (empty log because the check is `test -z "$(gofmt -l .)"`); second run passes.
## Tests
- `TestStoreLookupsReturnErrors`, `TestStoreListsReturnErrors`, `TestStoreWritesReturnErrors` in `internal/factory/store_err_test.go`: exercise itemErr/itemsErr/itemsWithStatusErr/setMetaErr (and the untouched task/status/doc methods) against the delegating store — pass unchanged; `go test ./...` (gate) passes unchanged.
## Follow-ups
- None for this task. T6 owns setStatusErr/taskErr/tasksErr/putDocErr; the next slice can drop the now-unused-in-factory scanItem/itemCols/inClause copies and the schema/migrations duplication.
