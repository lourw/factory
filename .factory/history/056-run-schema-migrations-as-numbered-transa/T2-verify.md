Verdict: PASS

## AC check
- AC2: ✅ TestFreshAndV1SchemasMatch (factory_test.go:548) hand-builds a literal v1 DB (v1 tables, meta.schema='1', v1 statuses/kinds; gate_runs w/o tree, agent_runs w/o tools; no factory_tags/agent_sessions/running_jobs/packet_refs), opens it with openStore, and reflect.DeepEquales schemaOf(old) vs schemaOf(fresh) over every table's PRAGMA table_info (cid/name/type/notnull/dflt/pk). v1 rows asserted mapped (item 1 ready/feat, item 2 merged/fix) and PRAGMA user_version == len(migrations) on both. TestMigrateV1 still passes. Focused package run PASS; full gate (format, lint, test, build) PASS.

## Findings
- [nit] Packet's verify command `factory test ./internal/factory/ -run '...'` cannot work with this repo's configured test_focused (`go test ./$(dirname {})`): extra args get eaten by dirname and the package collapses to ./internal ("no Go files" setup failure). Ran `factory test internal/factory/factory_test.go` (whole package, includes both target tests) plus the full gate instead. Not a code defect; flag for packet authors.
- [nit] factory_test.go:626: `rows.Err()` unchecked after the sqlite_master loop (the table_info loop does check cols.Err()); a mid-iteration query error there would silently yield a partial table list. No concrete failure observed.
- [nit] Diff is +107 lines vs the packet's ~60 estimate, all in factory_test.go (literal v1 block + schemaOf helper); no store.go changes, history.go/itemCols untouched.

Notes: v1 literals verified column-for-column against the current `schema` const, so a future column added directly to `schema` without an addColumn step would break this test exactly as intended (migration path can't add it). Step-11 mapping and user_version assertions match migrations 1-12 in store.go:197-228.
