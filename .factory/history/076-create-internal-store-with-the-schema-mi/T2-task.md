## Goal
Make `factory.Store` embed the new `*store.Store`: type aliases `Item = store.Item` / `Task = store.Task`, and `openStoreErr` delegates to `store.Open`. Behavior must be unchanged; no existing factory test may be edited.

## Read first (only these; use the line ranges; if lines drifted, locate by name)
- `internal/factory/store.go:1-125`: imports, `Item` struct (61-67), `Task` struct (69-73), `Store` struct (75-78), `openStoreErr` (103-125) — the only code you change
- `internal/store/store.go`: `Open`, `DB()`, `Root()` — the embedded package
- `internal/factory/cmd_must.go:157-162`: `openStore` wrapper — must keep compiling untouched
- `internal/factory/factory_test.go:618-650`: migration test references `migrations` and `s.db` — both must keep existing

## Do
Edit `internal/factory/store.go` only:
- Add import `factory/internal/store`.
- Replace the `Item` struct with `type Item = store.Item` and the `Task` struct with `type Task = store.Task`.
- `Store` struct becomes:
  ```go
  type Store struct {
      *store.Store
      db   *sql.DB
      root string
  }
  ```
  Keep `db` and `root` pointing at the same connection — the many `s.db` uses across internal/factory must keep compiling.
- `openStoreErr` body becomes:
  ```go
  st, err := store.Open(root, create)
  if err != nil {
      return nil, err
  }
  return &Store{Store: st, db: st.DB(), root: root}, nil
  ```
- Keep everything else in store.go byte-identical for now: `schema`, `migrations`, `migrate`, `meta`, `getDoc`, the Err-method bodies, `scanItem`/`dbPath` helpers. Existing factory tests reference `migrations` and `s.db`; later tasks replace the Err-method bodies; cleanup is a later slice. Do not delete them here.
- If a field/method name collides with a promoted store method the build will say so — nothing in internal/factory defines an exported `(s *Store)` method today, so no rename should be needed; report instead of renaming.

## Verify
- Do NOT edit or add any test. The existing suite is the test: `go test ./...` (via the full gate) must pass exactly as before, including `TestOpenStoreErrMissingDB` (store_err_test.go:85), the v1-migration test (factory_test.go:618-650) and `newTestStore` (factory_test.go:510).
- `factory gate` must pass.

## Constraints
- Expected size: ~35 changed lines in 1 file (internal/factory/store.go). Stop and report if much bigger.
- Do NOT touch: cmd_must.go, internal/store/*, any *_test.go.
- No CLI output changes (plain stdout is a contract).
- gofmt clean.

## Out of scope
- Delegating the Err methods (T5, T6); deleting duplicated bodies or helpers (T5/T6 and next slice); layering test (T3).
