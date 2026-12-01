## Goal
Turn six of store.go's Err methods into one-line delegations to the embedded `*store.Store` (embedded in T2; store methods exist from T1), deleting the duplicated bodies: `itemErr`, `itemsErr`, `itemsWithStatusErr`, `eventErr`, `execErr`, `setMetaErr`.

## Read first (only these; use the line ranges; if lines drifted, locate by name)
- `internal/factory/store.go`: `itemErr`, `itemsErr`, `itemsWithStatusErr`, `eventErr`, `execErr`, `setMetaErr` (search for each name) — replace each body
- `internal/store/store.go`: the target methods `Item`, `Items`, `ItemsWithStatus`, `Event`, `Exec`, `SetMeta`
- `internal/factory/store_err_test.go:9-83`: tests exercising these methods — they are your behavioral test

## Do
Edit `internal/factory/store.go` only. Replace each method with a one-line delegation (keep signatures exactly as they are; use the explicit embedded-field selector `s.Store.X`):
```go
func (s *Store) execErr(q string, args ...any) (sql.Result, error) { return s.Store.Exec(q, args...) }
func (s *Store) setMetaErr(key, val string) error                   { return s.Store.SetMeta(key, val) }
func (s *Store) itemErr(ref string) (Item, error)                   { return s.Store.Item(ref) }
func (s *Store) itemsErr(where string, args ...any) ([]Item, error) { return s.Store.Items(where, args...) }
func (s *Store) itemsWithStatusErr(sts []string) ([]Item, error)    { return s.Store.ItemsWithStatus(sts) }
func (s *Store) eventErr(itemID int, kind, msg string, n int) error { return s.Store.Event(itemID, kind, msg, n) }
```
- Delete only these six bodies. Leave `setStatusErr`, `taskErr`, `tasksErr`, `putDocErr`, `meta`, `getDoc`, `mergedSinceErr` and all helpers (`scanItem`, `itemCols`, `scanner`, `inClause`, `schema`, `migrations`, `dbPath`, ...) untouched — other code still uses them; T6 handles the task/status/doc group.
- If a compile or behavior mismatch appears (e.g. an error message differs from the deleted body), STOP and report it rather than changing the store package or any test.

## Verify
- Do NOT edit or add any test. Existing tests cover these paths: `factory test internal/factory/store_err_test.go`, then the full gate (`go test ./...`) must pass unchanged.

## Constraints
- Expected size: ~55 changed lines in 1 file (mostly deletions). Stop and report if much bigger.
- Do NOT touch: internal/store/*, cmd_must.go, any *_test.go, other store.go methods.
- Signatures and observable behavior (including error strings) unchanged.
- gofmt clean.

## Out of scope
- setStatusErr/taskErr/tasksErr/putDocErr (T6); deleting shared helpers or the factory schema/migrations copy (next slice); layering test (T3).
