Verdict: PASS

## AC check
- AC1: ✅ All four tests (TestMigrateV1, TestRunMigrationsTransactional, TestFreshAndV1SchemasMatch, TestMigrateParkedToReady) are in internal/store/migrate_test.go, package store, exercising the real `migrations`/`migrate`/`runMigrations` (internal/store/store.go:117,138,172,179). `factory test internal/store/migrate_test.go` passes; `factory gate --item 78 --task 1` passes (format, lint, test, build).

## Evidence / checks performed
- Assertions are verbatim ports of the originals (internal/factory/factory_test.go:550-740); same names, same expectations. Not tautological: they assert real PRAGMA user_version, hasColumn rollback of a bad step, reflect.DeepEqual schema diff, and migrated row statuses — all would fail if migrate/runMigrations broke.
- Helper replacements follow the packet: `s.Exec`/`s.Item` with error checks, `s.DB()`, `s.migrate()` with t.Fatal, `schemaOf(t, s *Store)`.
- Packet's Close-method check honored: `rg "func \(s \*Store\) Close"` finds nothing, so `t.Cleanup(func(){ s.DB().Close() })` is correct.
- Constraints held: diff is the single new file (+238/-0); internal/factory and internal/store/store.go untouched; factory-side test copies still present (T2 removes them).
- No symbol collisions with existing store test files (layering_test.go, store_test.go).

## Findings
- [nit] `internal/store/migrate_test.go`: 238 lines vs the packet's ~170 estimate; the excess is expanded inline error checks and cleanup registration, all packet-sanctioned. No action needed.
