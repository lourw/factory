Replace the ad-hoc column-patch migrate() with an ordered slice of
numbered migration steps tracked by PRAGMA user_version. Each step runs
in its own transaction with the version bump inside it, so a failing
step leaves both schema and user_version untouched and reopening an
up-to-date database applies nothing.

Adds TestRunMigrationsTransactional (injected failing step) and
TestFreshAndV1SchemasMatch, which hand-builds a v1 database and pins
that migrated and fresh schemas are identical.
