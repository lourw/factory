## Goal
Finish AC2: turn the last four store.go Err methods into one-line delegations to the embedded `*store.Store` (methods exist from T4), deleting the duplicated bodies: `setStatusErr`, `taskErr`, `tasksErr`, `putDocErr`.

## Read first (only these; use the line ranges; if lines drifted, locate by name)
- `internal/factory/store.go`: `setStatusErr`, `taskErr`, `tasksErr`, `putDocErr` (search for each name) — replace each body
- `internal/store/store.go`: the target methods `SetStatus`, `Task`, `Tasks`, `PutDoc`
- `internal/factory/store_err_test.go` and `internal/factory/factory_test.go` (`TestReadyAndStatusTransitions` at :522): behavioral tests for these paths

## Do
Edit `internal/factory/store.go` only. Replace each method with a one-line delegation (keep signatures exactly as they are):
```go
func (s *Store) setStatusErr(it Item, status, why string) error { return s.Store.SetStatus(it, status, why) }
func (s *Store) taskErr(it Item, ref string) (Task, error)      { return s.Store.Task(it, ref) }
func (s *Store) tasksErr(it Item) ([]Task, error)               { return s.Store.Tasks(it) }
func (s *Store) putDocErr(kind, body string, itemID, n int) error { return s.Store.PutDoc(kind, body, itemID, n) }
```
- The store package was copied from these bodies, so behavior must match: `bad status '%s' (one of: %s)`, `no task T%d in %s`, unchanged-status → nil with no event. If you spot ANY difference between a deleted body and its store counterpart (SQL, message, early return), STOP and report it rather than changing the store package or any test.
- Leave `meta`, `getDoc`, `mergedSinceErr`, `refreshItemStatusErr`, `resetTasksErr`, `parseRequires`, `unmetRequires` and helpers (`scanTask`, `taskCols`, `taskNErr`, `taskRe`, `statuses`, ...) untouched — later slices move them.

## Verify
- Do NOT edit or add any test. The full gate (`go test ./...`) must pass unchanged; pay attention to status-transition and task tests.

## Constraints
- Expected size: ~50 changed lines in 1 file (mostly deletions). Stop and report if much bigger.
- Do NOT touch: internal/store/*, cmd_must.go, any *_test.go, other store.go methods.
- Signatures and observable behavior (including error strings and plain stdout) unchanged.
- gofmt clean.

## Out of scope
- `meta`/`getDoc`/`mergedSinceErr` delegation and deletion of now-dead helpers/schema copy (next slice); layering test (T3).
