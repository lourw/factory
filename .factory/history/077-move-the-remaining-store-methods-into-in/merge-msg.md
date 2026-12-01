Move all remaining row access from internal/factory into error-returning
internal/store methods: agent runs/sessions, running jobs, gate runs and
lookups, packet refs, gate rows, stats and history queries. runGate/runSetup
now return store errors to the runner (storeErr) instead of exiting, and
TestOnlyStoreGoTouchesDB guards that only store.go touches s.db.
SQL was moved verbatim; classification of packet refs stays in factory.
