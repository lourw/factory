Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/store.go`: new package `store` — schema const (base schema + packet_refs folded in), Item/Task types, Store with DB()/Root() accessors, Open(root, create) (verbatim openStoreErr body incl. "no factory db in %s" message, WAL/busy_timeout pragmas, SetMaxOpenConns(1), migrate + Close on failure), migration machinery verbatim (migration, execSQL, addColumn, migrations with step 1 = execSQL(schema), migrate, runMigrations, hasColumn), helpers now/contains/dbPath, itemCols/scanner/scanItem/inClause, and exported Exec, Meta (sql.ErrNoRows → "", nil), SetMeta, Item ("no item '%s'"), Items, ItemsWithStatus, Event. SQL and error strings byte-identical to internal/factory.
- `internal/store/store_test.go`: TestOpenAndItemLookups per the packet.
## Tests
- `TestOpenAndItemLookups` in `internal/store/store_test.go`: proves Open+migrate (user_version == len(migrations)), missing-db error contract, insert + Item lookup by id and slug, Items/ItemsWithStatus filters, `no item '999'` error, Event insert (row count 1), SetMeta/Meta incl. missing-key → ("", nil).
## Follow-ups
- `contains` is currently unused in package store (kept per packet; used by later tasks T4/T5 when more methods move in).
- Task/Tasks/SetStatus/GetDoc/PutDoc deliberately not added (packet puts them in T4); AC1's full method list lands across T4.
- No Close() on the test store: sqlite files live in t.TempDir(); no finalizer issues observed.
