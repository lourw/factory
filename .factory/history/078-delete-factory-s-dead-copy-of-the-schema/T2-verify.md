Verdict: PASS

## AC check
- AC2: ✅ `rg -n "hasColumn|runMigrations|\bmigrations\b|refsSchema|schemaOf" internal/factory` → no output; `rg -n -w "schema|migration|migrate|execSQL|addColumn" internal/factory` → no output (all nine identifiers gone, no mentions even in comments). `factory gate --item 78 --task 2` → PASS (format, lint, test, build).

## Evidence
- Diff is pure deletion: 3 files, 0 insertions, 320 deletions. store.go drops the `schema` const and the migration block (`migration`/`execSQL`/`addColumn`/`migrations`/`migrate`/`runMigrations`/`hasColumn`); stale.go drops `refsSchema`; factory_test.go drops TestMigrateV1, TestRunMigrationsTransactional, TestFreshAndV1SchemasMatch, TestMigrateParkedToReady, schemaOf.
- Keepers intact: `statuses` var (store.go:19) and `configKeys` (store.go:76).
- Imports correct: `database/sql` kept in store.go (still used at store.go:40,129); `database/sql`/`errors`/`fmt` dropped from factory_test.go; retained `os`/`filepath`/`reflect` all still used. Lint+build pass.
- No dangling callers: repo-wide `rg -w migrate` finds matches only inside internal/store. internal/factory openStoreErr delegates to store.Open, and internal/store's schema includes packet_refs, so the deleted refsSchema copy is genuinely dead.
- internal/store untouched: `git show 4ede31f36e2f --stat -- internal/store` empty. The 4 deleted tests exist under identical names in internal/store/migrate_test.go, so coverage moved rather than vanished (T1).

## Findings
- [nit] README.md:170: code map still lists internal/factory/store.go as "schema, migrations, items/tasks/docs/events". Stale after this deletion (those live in internal/store now). Out of packet scope (pure deletion, internal/factory only); update the map line in a follow-up.
