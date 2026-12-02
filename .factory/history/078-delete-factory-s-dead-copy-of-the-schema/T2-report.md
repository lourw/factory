Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: Deleted `const schema` (old lines 18-44) and the migration block — `migration` type, `execSQL`, `addColumn`, `var migrations`, `Store.migrate`, `Store.runMigrations`, `hasColumn` (old lines 103-212). Kept `var (... statuses ...)` and `configKeys`. Imports unchanged: `database/sql` still used by `db *sql.DB` and `execErr`, `fmt` still used widely.
- `internal/factory/stale.go`: Deleted `const refsSchema` (old lines 15-19).
- `internal/factory/factory_test.go`: Deleted `TestMigrateV1`, `TestRunMigrationsTransactional`, `TestFreshAndV1SchemasMatch`, `schemaOf`, `TestMigrateParkedToReady` (old lines 550-720; ported to internal/store in T1). Removed imports that became unused: `database/sql`, `errors` (deletion made them dead immediately) and `fmt` (dead only after all deletions; caught by the gate's first attempt).
Pure deletion: 320 lines removed, 0 added across 3 files; internal/store untouched.
## Tests
- No new test (packet: T1's internal/store/migrate_test.go covers AC1; this task is pure deletion). `factory gate` (format, lint, test, build) passes, including the full internal/factory test suite without the deleted tests.
- `rg -n "hasColumn|runMigrations|\bmigrations\b|refsSchema|schemaOf" internal/factory` → no matches. Broader check `rg -n "\bschema\b|\bmigration\b|\bexecSQL\b|\baddColumn\b|\bmigrate\b" internal/factory` also → no matches (AC2 satisfied).
## Follow-ups
- First gate attempt failed lint on `"fmt" imported and not used` in factory_test.go; fixed and second attempt passed. The packet guessed `errors`/`database/sql` for the test file and `database/sql` for store.go; store.go's `database/sql` is actually still needed, and `fmt` additionally became unused — compiler-driven as the packet directed.
- Carried from T1 (not touched here): bare `factory test internal/factory` dir pattern reports "[setup failed]"; internal/factory e2e looked flaky in T1's first gate run — this task's gate ran clean twice of the four checks, no flake seen.
