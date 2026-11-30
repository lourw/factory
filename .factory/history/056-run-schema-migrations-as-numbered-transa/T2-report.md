Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/factory_test.go`: added `TestFreshAndV1SchemasMatch` after `TestRunMigrationsTransactional`, plus the `schemaOf` helper and a `fmt` import. The test hand-builds a literal v1 database (v1 items table without scope/park_reason/merged_sha/slot/rerun_from/requires/rescopes, gate_runs without tree, agent_runs without tools, no factory_tags/agent_sessions/running_jobs/packet_refs, `meta.schema='1'`, v1-status rows), opens it with `openStore`, and compares against a fresh `openStore` database. No changes to `store.go` were needed — the comparison passed as-is.
## Tests
- `TestFreshAndV1SchemasMatch` in `internal/factory/factory_test.go`: proves a migrated v1 db has identical tables and `PRAGMA table_info` (cid, name, type, notnull, dflt_value, pk per column) to a fresh db, keeps its rows mapped to v2 (`a` → ready/feat, `b` → merged/fix), and that both end at `PRAGMA user_version == len(migrations)`.
- Ran `factory test internal/factory/factory_test.go` (whole package incl. `TestMigrateV1`): PASS. The packet's `-run` verify form hits the known harness quirk (rewrites the arg to `./internal` → setup failed), same as noted in T1.
## Follow-ups
- Diff is 107 lines vs the packet's ~60 estimate: the literal v1 schema (~26 lines) the packet mandated plus the table_info-scanning helper. No scope creep; noted rather than stopped.
- Out of scope per packet: intermediate historical schemas are not covered, only v1 → fresh.
