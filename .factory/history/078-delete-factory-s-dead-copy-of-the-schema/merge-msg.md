internal/factory carried a private duplicate of the schema, refs schema,
and migration machinery that nothing used anymore. Delete it (320 lines)
and port the four migration tests (v1 upgrade, transactional rollback,
fresh-vs-v1 schema match, parked-to-ready) to internal/store so they
exercise the real migrations in package store.

Removes a drift hazard: schema changes no longer need a second edit in
a dead copy, and the tests now guard the code that actually runs.
