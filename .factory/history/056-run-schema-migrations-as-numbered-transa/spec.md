## Problem
`internal/factory/store.go` migrates databases ad hoc: the schema version is compared as a string (`v < "2"`), columns are added from a hand-kept ALTER list that fresh databases also go through (the base CREATE lacks slot/requires/rerun_from), and nothing runs in a transaction, so a failure half-way leaves a half-migrated database. Every new column or data fix (items 044, 046) grows that list without ordering or atomicity.
## Acceptance criteria
- **AC1**: migrations are an ordered slice tracked by `PRAGMA user_version`; each step runs in its own transaction, a failing step leaves the schema and `user_version` unchanged, and reopening an up-to-date database runs no steps (a test with an injected failing step checks this)
- **AC2**: a fresh database and a hand-built v1 database (v1 tables, `meta.schema='1'`, v1 statuses/kinds) opened with `openStore` have the same tables and identical `PRAGMA table_info` for every table, and the v1 rows are kept and mapped to v2 statuses/kinds (`TestMigrateV1` keeps passing)
## Out of scope
- Down migrations, a migration CLI command, or changing any column's meaning.
- Changes to `history.go` import/export.
## Assumptions
- Requires items 044 and 046 merged. 044 adds the `items.rescopes` column to the migrate column list, 046 adds the parked → ready data UPDATEs in `migrate`. Both must be folded in as numbered steps (in their current order, after the existing ones), not left as ad-hoc code.
- Adoption of existing databases: they have `user_version` 0, so every step runs from 1. Every step that exists today is written to be idempotent (CREATE IF NOT EXISTS, add-column only if missing, UPDATEs that are no-ops once applied), so no data is lost and no separate detection is needed. Steps added later only need to be idempotent if they could already be applied by hand.
- Step 1 is the v1 base layout: the current `schema` minus `items.scope/park_reason/merged_sha`, which become add-column steps, so fresh and old databases take the same path and end with identical column order.
- `meta.schema` is still written as `'2'` by the v2 data step, for older binaries.
- Tests that call `s.migrate()` to re-run migrations on an already-open store first reset `PRAGMA user_version=0`, which is what a real pre-migration database looks like.
