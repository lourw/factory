## Problem
Item 076 moved the SQLite schema and migrations into internal/store, and `openStoreErr` now opens the database with `store.Open`. internal/factory still has its own copy: `schema`, `migration`, `execSQL`, `addColumn`, `migrations`, `migrate`, `runMigrations`, `hasColumn` in store.go and `refsSchema` in stale.go. Nothing in production calls that copy; only four tests in factory_test.go do. Those tests guard the wrong copy, so a migration added only to internal/store goes untested, and a migration added only to factory looks tested but never runs.
## Acceptance criteria
- **AC1**: The migration tests (v1 upgrade, transactional rollback, fresh-vs-v1 schema match, parked-to-ready) run against internal/store's `migrations`/`migrate`/`runMigrations` in package store and pass
- **AC2**: internal/factory defines none of `schema`, `refsSchema`, `migration`, `execSQL`, `addColumn`, `migrations`, `migrate`, `runMigrations`, `hasColumn`, and the gate passes
## Out of scope
- The delegating `*Err` wrappers on factory.Store (separate item)
- Changing any migration step or the schema itself
## Assumptions
- internal/store's schema already includes packet_refs (internal/store/store.go:49), so dropping refsSchema loses nothing
