## Goal
Remove the dead migration code from internal/factory now that internal/store's tests cover it.
## Read first (only these; use the line ranges)
- `internal/factory/store.go:18-44`: `const schema` (delete)
- `internal/factory/store.go:103-212`: migration type, execSQL, addColumn, migrations, migrate, runMigrations, hasColumn (delete all)
- `internal/factory/stale.go:15-19`: `const refsSchema` (delete)
- `internal/factory/factory_test.go:550-720`: the four migration tests and schemaOf (delete; ported in T1)
## Do
- Delete the ranges above. Keep `var (... statuses ...)` at store.go:46-60 and `configKeys` at store.go:215+.
- Remove imports that become unused (likely `database/sql` in store.go; `errors`/`database/sql` in factory_test.go): let the compiler tell you via `factory gate`.
- `rg -n "hasColumn|runMigrations|\bmigrations\b|refsSchema|schemaOf" internal/factory` must return nothing.
## Verify
- `factory gate` passes (pure deletion; no new test needed: T1's tests cover AC1).
## Constraints
- Pure deletion, ~190 lines removed, nothing added. Do not touch internal/store.
