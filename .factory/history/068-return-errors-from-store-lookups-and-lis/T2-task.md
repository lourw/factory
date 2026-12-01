## Goal
Every multi-row query in store.go returns its error; exiting wrappers with the old names go to cmd_must.go.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:427-451`: `items`, `itemsWithStatus`
- `internal/factory/store.go:482-532`: `agentSessions`, `addRunningJob`, `runningJobs`
- `internal/factory/store.go:639-650`: `tasks`
- `internal/factory/store.go:774-778`: `mergedSince`
- `internal/factory/cmd_must.go`: wrapper style from T1

## Do
1. In store.go rename and convert: `itemsErr(where string, args ...any) ([]Item, error)`, `itemsWithStatusErr(sts []string) ([]Item, error)`, `tasksErr(it Item) ([]Task, error)`, `agentSessionsErr() ([]string, error)`, `addRunningJobErr(itemID int, label, agent string) (int64, error)`, `runningJobsErr() ([]runningJob, error)`, `mergedSinceErr(ts float64) ([]Item, error)`. Each: return the `Query`/`Scan`/`rows.Err()` error instead of `check`; `tasksErr` and `itemsErr` also check `rows.Err()` after the loop.
2. Inside store.go, store methods that call these (e.g. `itemsWithStatusErr` → `itemsErr`, `mergedSinceErr` → `itemsErr`) use the Err forms.
3. Add exiting wrappers with the old names and signatures to cmd_must.go, e.g. `func (s *Store) tasks(it Item) []Task { ts, err := s.tasksErr(it); check(err); return ts }`.
4. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestStoreListsReturnErrors` in `internal/factory/store_err_test.go`: open a store, `s.db.Close()`, then each of `s.itemsWithStatusErr(inFlight)`, `s.tasksErr(Item{ID: 1})`, `s.agentSessionsErr()`, `s.runningJobsErr()`, `s.mergedSinceErr(0)` returns a non-nil error (and the test process is still alive to assert it).
- `factory test internal/factory`, then the full gate.

## Constraints
- ~75 changed lines across store.go, cmd_must.go and the test.
- Don't touch: callers outside store.go; `refreshItemStatus`, `markRerun`, `park` (next item).

## Out of scope
- Writes, openStore, registry (next item).
