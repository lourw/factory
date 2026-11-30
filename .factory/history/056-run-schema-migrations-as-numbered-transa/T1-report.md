Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: `schema` const dropped `scope`/`park_reason`/`merged_sha` from the `items` CREATE; added `migration` type, `execSQL`, `addColumn`, ordered `var migrations` (12 numbered steps: base schema, 9 add-columns in the old list order, v1→v2 UPDATEs unconditionally, parked→ready); added `(s *Store) runMigrations(ms []migration) error` reading `PRAGMA user_version` and running each step in its own tx, bumping `user_version` inside the same tx, rollback + `migration N: %w` on error; `migrate()` is now `check(s.runMigrations(migrations))`; `openStore` no longer execs the schema directly; `hasColumn` is a free function taking a `Query`-capable interface (`*sql.Tx` or `*sql.DB`) and returning errors.
- `internal/factory/factory_test.go`: added `TestRunMigrationsTransactional`; `TestMigrateV1` and `TestMigrateParkedToReady` reset `PRAGMA user_version=0` before `s.migrate()`; added `database/sql` and `errors` imports.

Continued from the interrupted attempt: kept its implementation, removed the leftover temporary probe test `TestProbeGofmtTmp`, and fixed a nil-`tx` panic in `runMigrations` (old code called `tx.Rollback()` even when `s.db.Begin()` failed).

## Tests
- `TestRunMigrationsTransactional` in `internal/factory/factory_test.go`: fresh db lands at `user_version == len(migrations)`; an appended failing step (adds a column, then errors) returns non-nil, leaves `user_version` unchanged, and rolls back the added column (`hasColumn(s.db,"items","zz")` false); re-running on an up-to-date db runs no steps and returns nil.
- `TestMigrateV1`, `TestMigrateParkedToReady` still pass with the `user_version=0` reset (steps re-run idempotently).
- `factory test internal/factory/factory_test.go` PASS (whole package); `factory gate --item 56 --task 1` PASS on first attempt.

## Follow-ups
- Packet's verify command `factory test ./internal/factory/ -run '...'` cannot work with the configured `test_focused` (`go test ./$(dirname {})` swallows the `-run` arg; known harness quirk per 059/T1-verify). Used the file-path form, which runs the whole package.
- Size came in ~162 changed lines vs the ~80 estimate because the packet's prescribed layout (one `// N:` comment + one line per migration step, free-function `hasColumn` signature split by gofmt) is inherently verbose; no extra scope was added.
- `runMigrations` returns the wrapped error when `Begin` itself fails without calling rollback (there is no tx to roll back); the packet's "on any error tx.Rollback()" would panic on nil.
