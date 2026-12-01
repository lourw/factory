## Goal
Add the remaining data methods to package `factory/internal/store` (created by T1): `Task`, `Tasks`, `SetStatus`, `GetDoc`, `PutDoc` — error-returning copies of store.go's `taskErr`/`tasksErr`/`setStatusErr`/`getDoc`/`putDocErr` — plus tests. internal/factory is NOT modified.

## Read first (only these; use the line ranges; if lines drifted, locate by name)
- `internal/store/store.go` (whole file — your base; has `Open`, `Exec`, `Item`, `Event`, `Meta`, `now`, `contains`, Store with `db`)
- `internal/factory/store.go:541-585`: `taskCols`, `scanTask`, `taskNErr`, `taskErr`, `tasksErr` — copy sources
- `internal/factory/store.go:502-517` (`setStatusErr`), `675-681` (`getDoc`), `699-704` (`putDocErr`) — copy sources
- `internal/factory/store.go:45-50` (`statuses` list) and `:56` (`taskRe` regex)

## Do
1. In `internal/store/store.go` add (SQL and error strings byte-identical to the originals):
   - `var statuses = []string{"backlog", "ready", "building", "judging", "merging", "merged", "dropped"}` (identical list) and `var taskRe = regexp.MustCompile(`^[Tt]?(\d+)$`)`.
   - `taskCols` const, `scanTask`, `taskNErr` — copied verbatim (unexported).
   - `func (s *Store) Task(it Item, ref string) (Task, error)` — taskErr's body; missing row → error `no task T%d in %s`.
   - `func (s *Store) Tasks(it Item) ([]Task, error)` — tasksErr's body.
   - `func (s *Store) SetStatus(it Item, status, why string) error` — setStatusErr's body using `s.Exec` and `s.Event`; invalid status → `bad status '%s' (one of: %s)`; unchanged status → nil with no event row.
   - `func (s *Store) GetDoc(kind string, itemID, n int) (string, error)` — getDoc's body but: sql.ErrNoRows → `("", nil)`; any other scan error → `("", err)`.
   - `func (s *Store) PutDoc(kind, body string, itemID, n int) error` — putDocErr's body.
2. Add tests to `internal/store/store_test.go` (see Verify).

## Verify
- Add `TestTasksSetStatusAndDocs` in `internal/store/store_test.go`:
  - Open temp store; insert an item with slug "t4" via `s.Exec`; fetch `it` via `s.Item("t4")`.
  - `s.Exec("INSERT INTO tasks(item_id,n,title,status,updated) VALUES(?,?,?,?,"+fmt.Sprintf("%v",now())+")", it.ID, 1, "Do it", "todo")` (or pass updated as `?` with `now()`).
  - `s.Tasks(it)` → 1 task with Title "Do it"; `s.Task(it, "T1")` and `s.Task(it, "1")` both succeed; `s.Task(it, "T7")` → error containing `no task T7 in 001`.
  - `s.SetStatus(it, "ready", "why")` → nil; `s.Item("t4").Status` == "ready"; events has 1 row kind "status" msg `ready (why)` (query via `s.DB()`).
  - Re-fetch the now-ready item; `s.SetStatus(ready, "ready", "")` → nil and still 1 event row (unchanged-status early return).
  - `s.SetStatus(it, "bogus", "")` → error containing "bad status".
  - `s.PutDoc("spec", "BODY", it.ID, 0)` → nil; `s.GetDoc("spec", it.ID, 0)` → "BODY", nil; `s.GetDoc("missing", it.ID, 0)` → "", nil.
- `factory test internal/store/store_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~100 changed lines across 2 files. Stop and report if much bigger.
- Do NOT modify any file under internal/factory.
- Error strings byte-identical to the originals.
- No imports of factory/internal/gitx, factory/internal/tui or os/exec; no os.Exit.
- gofmt clean.

## Out of scope
- Embedding/delegation in internal/factory (T2/T5/T6); layering test (T3); changing the statuses list.
