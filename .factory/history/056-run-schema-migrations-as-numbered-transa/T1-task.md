## Goal
`migrate` runs an ordered `migrations` slice from `PRAGMA user_version`, one transaction per step, bumping `user_version` inside the same transaction. Fresh databases go through the same steps.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:18-44`: `schema` const (base CREATEs; `items` has scope, park_reason, merged_sha inline)
- `internal/factory/stale.go:13-17`: `refsSchema` (packet_refs table)
- `internal/factory/store.go:159-216`: `openStore` (159: execs `schema + refsSchema`, then calls `migrate`), `migrate` (176: ALTER list 177-186 incl. `rescopes` from item 044, parked → ready UPDATEs 187-189 from item 046, v1→v2 UPDATEs behind `v < "2"` at 190-199), `hasColumn` (202)
- `internal/factory/factory_test.go:462-465`: `newTestStore`
- `internal/factory/factory_test.go:502-532`: `TestMigrateV1` (502) and `TestMigrateParkedToReady` (512)
- Ranges match the factory tip (c269fe2).

## Do
1. `schema` const: remove `scope`, `park_reason`, `merged_sha` from the `items` CREATE (they become steps). Leave the other tables unchanged.
2. Change `hasColumn` (store.go:202) to a free function `hasColumn(q interface{ Query(string, ...any) (*sql.Rows, error) }, table, col string) (bool, error)` so it works on a `*sql.Tx`; return errors instead of `check`ing internally. It is only used by migrate. (`db.SetMaxOpenConns(1)`: querying `s.db` while a tx is open deadlocks, so steps must only use `tx`.)
3. Add:
   ```go
   // migration is one schema step. PRAGMA user_version counts the steps applied.
   // Steps that existed before user_version (1..N today) must be idempotent: existing
   // databases start at user_version 0 and run them all.
   type migration func(tx *sql.Tx) error
   func execSQL(q string) migration
   func addColumn(table, col, def string) migration // ALTER only if hasColumn(tx,...) is false
   ```
4. `var migrations = []migration{...}` in this order:
   1. `execSQL(schema + refsSchema)`
   2. add-column steps in the existing list order (store.go:178-181): items.scope, items.park_reason, items.merged_sha, items.slot, agent_runs.tools, gate_runs.tree, items.rerun_from, items.requires, then items.rescopes (044)
   3. v1→v2 step: the two existing `UPDATE items SET status = CASE ...` / `kind = CASE ...` statements plus the `meta` schema='2' upsert (store.go:191-198), unconditionally (they're idempotent; drop the `v < "2"` string check)
   4. parked → ready step: 046's two UPDATEs (store.go:188-189; tasks first, then items), unchanged
   Number each with a `// N:` comment.
5. `func (s *Store) runMigrations(ms []migration) error`: read `PRAGMA user_version` into `v`; for `i := v; i < len(ms); i++`: `tx, err := s.db.Begin()`, run `ms[i](tx)`, then `tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", i+1))`, `tx.Commit()`; on any error `tx.Rollback()` and return `fmt.Errorf("migration %d: %w", i+1, err)`.
6. `migrate()` becomes `check(s.runMigrations(migrations))`. `openStore`: drop the `db.Exec(schema + refsSchema)` call (step 1 does it).
7. `TestMigrateV1` and `TestMigrateParkedToReady`: add `s.exec("PRAGMA user_version=0")` before `s.migrate()` (otherwise `newTestStore` has already run every step and `migrate()` is a no-op).

## Verify
- Add `TestRunMigrationsTransactional` in `internal/factory/factory_test.go` after `TestMigrateV1`:
  - `s := newTestStore(t)`; `PRAGMA user_version` == `len(migrations)`
  - `bad := func(tx *sql.Tx) error { if _, err := tx.Exec("ALTER TABLE items ADD COLUMN zz TEXT"); err != nil { return err }; return errors.New("boom") }`
  - `err := s.runMigrations(append(migrations[:len(migrations):len(migrations)], bad))` is non-nil; `user_version` still `len(migrations)`; `hasColumn(s.db, "items", "zz")` false
  - `s.runMigrations(migrations)` returns nil (no steps run)
  - `factory_test.go` does not import `errors` today; add the import.
- `factory test ./internal/factory/ -run 'TestRunMigrationsTransactional|TestMigrateV1|TestMigrateParkedToReady'` passes, then the full gate

## Constraints
- Expected size: ~80 changed lines across 2 files (`store.go`, `factory_test.go`). If it's much bigger, stop and report.
- Don't touch: `itemCols`/`scanItem`, history.go, statuses.

## Out of scope
- The fresh-vs-v1 `table_info` comparison test (T2).
