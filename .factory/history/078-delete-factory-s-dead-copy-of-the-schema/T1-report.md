Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/migrate_test.go`: New file (package store). Ports TestMigrateV1, TestRunMigrationsTransactional, TestFreshAndV1SchemasMatch, schemaOf, and TestMigrateParkedToReady from internal/factory/factory_test.go:550-720 to test internal/store's real `migrations`/`migrate`/`runMigrations`. Adds `newTestDB` helper per packet (Store has no Close method — verified — so cleanup uses `s.DB().Close()`). Factory helper calls replaced: `s.exec` → `s.Exec` with error checks, `s.db` → `s.DB()`, `s.migrate()` → error-checked, `s.item(...)` → `s.Item(...)` with error checks, `openStore(...)` → `Open(...)` with error checks (old/fresh stores also closed via t.Cleanup). Assertions and SQL copied verbatim.
## Tests
- `internal/store/migrate_test.go` via `factory test internal/store/migrate_test.go`: PASS — proves the four migration tests run against internal/store and pass (v1 upgrade, transactional rollback, fresh-vs-v1 schema match, parked-to-ready).
- `factory gate --item 78 --task 1`: PASS (format, lint, test, build).
## Follow-ups
- First gate attempt failed in `internal/factory` (e2e runner log: "sql: database is closed" / retry churn). Unrelated to this change — the only change is a new test file in internal/store; tracked files were unmodified (`git diff HEAD` empty) and `factory test internal/factory/factory_test.go` passed on its own. Retry of the gate passed all checks; looks like a flaky/timing-sensitive internal/factory e2e test worth watching.
- `factory test internal/factory` (bare dir pattern) reports "[setup failed]"; use a test-file path instead. Not fixed here (out of scope).
