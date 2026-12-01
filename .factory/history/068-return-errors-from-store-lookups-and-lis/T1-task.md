## Goal
Error-returning core lookups in store.go; `dieError`, `die`, `check`, `git` and the exiting `exec`/`item`/`taskN`/`task`/`setStatus`/`event` live in a new `internal/factory/cmd_must.go`.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:98-109`: `dieError`, `die`, `check` (move; `die` now panics with `dieError` and `Main`/run jobs recover it — same package, so moving the type keeps them compiling)
- `internal/factory/store.go:137-141`: `git` (move; `gitOut` stays)
- `internal/factory/store.go:342-346`: `exec`
- `internal/factory/store.go:413-425`: `item`
- `internal/factory/store.go:453-455`: `event`
- `internal/factory/store.go:539-552`: `setStatus`
- `internal/factory/store.go:621-637`: `taskN`, `task`

## Do
1. In store.go replace each function with its error form (same body, errors returned instead of `die`/`check`):
   - `func (s *Store) execErr(q string, args ...any) (sql.Result, error) { return s.db.Exec(q, args...) }`
   - `func (s *Store) itemErr(ref string) (Item, error)`: final line `return Item{}, fmt.Errorf("no item '%s'", ref)`
   - `func (s *Store) eventErr(itemID int, kind, msg string, n int) error` via `execErr`
   - `func (s *Store) setStatusErr(it Item, status, why string) error`: `fmt.Errorf("bad status '%s' (one of: %s)", ...)`; use `execErr` and `eventErr`, returning the first error
   - `func taskNErr(ref string) (int, error)`: `fmt.Errorf("bad task ref '%s' (use T3 or 3)", ref)`
   - `func (s *Store) taskErr(it Item, ref string) (Task, error)`: propagate `taskNErr`; not found → `fmt.Errorf("no task T%d in %s", n, fid(it.ID))`
2. Create `internal/factory/cmd_must.go` with a file comment: `// Exiting forms of library helpers. Only commands (cmd_*.go, main.go) may call these; library code calls the Err forms and returns or logs the error.` Move `dieError`, `die`, `check` and `git` here unchanged (die's panic-based body and its `// dieError is what die panics with; Main and run jobs recover it.` comment go too), and add one-line wrappers with the old names and signatures, e.g. `func (s *Store) item(ref string) Item { it, err := s.itemErr(ref); check(err); return it }`, likewise `exec` (returns `sql.Result`), `event`, `setStatus`, `taskN`, `task`.
3. Fix imports (`go build ./...`), `gofmt -w`.

## Verify
- Add `TestStoreLookupsReturnErrors` in new `internal/factory/store_err_test.go` (copy `newTestStore`/`addItem` usage from `internal/factory/groom_test.go:10-17`): `s.itemErr("999")` error equals `no item '999'`; `taskNErr("x")` error contains `bad task ref 'x'`; `s.taskErr(it, "T9")` error equals `no task T9 in 001`; `s.setStatusErr(it, "bogus", "")` error starts with `bad status 'bogus'` and the item's status is unchanged.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~75 changed lines across store.go, cmd_must.go and the test. Messages must stay byte-identical (commands surface them via `die`, which `Main` prints and exits on).
- Don't touch: any caller outside store.go — including `main.go` and `scheduler.go`, which recover `dieError` by name and keep compiling once the type moves with `die`.

## Out of scope
- List queries (T2), writes and openStore (next item).
