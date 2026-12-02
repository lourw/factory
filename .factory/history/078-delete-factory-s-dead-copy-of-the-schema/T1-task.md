## Goal
Copy the migration tests out of internal/factory/factory_test.go into a new internal/store/migrate_test.go (package store) so they test the real migrations. Do not delete the factory copies yet (T2 does).
## Read first (only these; use the line ranges)
- `internal/factory/factory_test.go:550-720`: TestMigrateV1, TestRunMigrationsTransactional, TestFreshAndV1SchemasMatch, schemaOf helper, TestMigrateParkedToReady (the source to port)
- `internal/store/store.go:95-215`: Open, migrations, migrate, runMigrations, hasColumn (the code under test)
- `internal/store/store_test.go:1-30`: how store tests open a store (`Open(t.TempDir(), true)`, `s.DB()`, `s.Exec`)
## Do
- Create `internal/store/migrate_test.go`, `package store`.
- Add a tiny helper `func newTestDB(t *testing.T) *Store { s, err := Open(t.TempDir(), true); if err != nil { t.Fatal(err) }; t.Cleanup(func(){ s.DB().Close() }); return s }` (check `Store` has no Close method first with `rg -n "func \(s \*Store\) Close" internal/store`; use it if it exists).
- Port each test with the same name and assertions. Replace factory helpers: `s.exec(q, ...)` → `s.Exec(q, ...)` with error check; `s.db` → `s.DB()` (or `s.db`, it is the same package); `s.migrate()` → `if err := s.migrate(); err != nil { t.Fatal(err) }`; `s.item("1")` → `s.Item("1")` with error check.
- Port `schemaOf` with signature `schemaOf(t *testing.T, s *Store)`.
## Verify
- `factory test internal/store/migrate_test.go` passes, then `factory gate`.
## Constraints
- New file only (~170 lines, mostly verbatim port). Don't touch internal/factory in this task. Don't change internal/store/store.go.
