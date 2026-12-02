## Goal
Delete `itemErr`, `itemsErr`, `itemsWithStatusErr`, `taskErr`, `tasksErr` from internal/factory/store.go and rewrite every call site to the embedded method.
## Read first (only these; use the line ranges)
- `internal/factory/store.go (itemErr)`, `(itemsErr)`, `(itemsWithStatusErr)`, `(taskErr)`, `(tasksErr)`: each is `return s.Store.X(...)`
- `internal/factory/layering_test.go:48-58`: structural test pattern
## Do
- For each wrapper: `rg -nw <name> internal/factory` and rewrite each `x.<name>(` to `x.<Method>(`: itemErr→Item, itemsErr→Items, itemsWithStatusErr→ItemsWithStatus, taskErr→Task, tasksErr→Tasks. This includes callers in cmd_must.go and in _test.go files.
- Delete the five wrapper functions and their doc comments.
- Add `TestNoItemTaskForwarders` to internal/factory/layering_test.go: read every non-test .go file in the package dir and fail if any contains `func (s *Store) itemErr(`, `itemsErr(`, `itemsWithStatusErr(`, `taskErr(` or `tasksErr(` as a method definition.
## Verify
- `factory test internal/factory/layering_test.go`, then `factory gate`.
## Constraints
- ~50 one-line call-site edits plus the deletion; no behaviour change. Don't touch internal/store or other wrappers.
