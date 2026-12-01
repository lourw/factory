Status: done
Gate: PASS (format, lint, test, build)

## Changed
- `internal/factory/store.go`: added import `factory/internal/store`; replaced the `Item` struct with `type Item = store.Item` and the `Task` struct with `type Task = store.Task`; embedded `*store.Store` in `Store` (kept `db *sql.DB` and `root string` fields pointing at the same connection so the many `s.db`/`s.root` uses keep compiling); `openStoreErr` body replaced with delegation to `store.Open(root, create)` returning `&Store{Store: st, db: st.DB(), root: root}`. Everything else in store.go (schema, migrations, migrate, meta, getDoc, Err-method bodies, scanItem/dbPath helpers) untouched. 1 file, +7/-27.

## Tests
- No tests added or edited per packet; the existing suite is the test.
- `factory test internal/factory/store_err_test.go`: PASS — covers `TestOpenStoreErrMissingDB` (the "no factory db in %s" error now produced by `store.Open`).
- `factory test internal/factory/factory_test.go`: PASS — covers `newTestStore` and the v1-migration test (references `migrations` and `s.db`, both still present).
- `factory gate --item 76 --task 2`: PASS on all four checks (format, lint, test, build), so `go test ./...` passes without editing any existing factory test.

## Follow-ups
- No name collisions occurred: nothing in internal/factory defines exported `(s *Store)` methods, so no renames were needed (as the packet predicted).
- Remaining duplication (schema/migrations/migrate/meta/getDoc/Err-method bodies, scanItem/dbPath in internal/factory) is deliberately kept for T5/T6 cleanup per packet.
- Note: passing two test files to `factory test` at once reported a spurious "[setup failed]" line alongside a passing package run; running them one at a time passes cleanly. Harness quirk, unrelated to this change.
