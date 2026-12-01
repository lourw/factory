Verdict: PASS

## AC check
- AC1: ✅ Open + migrate proven by TestOpenAndItemLookups (PRAGMA user_version == len(migrations) fails if migrate is skipped; Open(missing,false) asserts "no factory db in" and nil store). Item/Items/ItemsWithStatus/Event/Meta/SetMeta/Exec exported, error-returning, bodies byte-identical to the Err forms in internal/factory/store.go (compared vs 519ba34); "no item '999'" error asserted. Task type exported. Note: AC1 also lists Tasks/SetStatus/GetDoc/PutDoc, but the packet and task title explicitly defer those to T4 — implementing them here would violate the packet's Out-of-scope; judged against the packet, in-scope surface is complete. AC's "insert/lookup of an item and a task" is only covered for items (packet's Verify prescribes only TestOpenAndItemLookups).

## Findings
- [nit] `internal/store/store.go:41`: merged schema drops the blank line present between `running_jobs(...)` and `packet_refs(` in the original `schema + refsSchema` concatenation (internal/factory/store.go:44 + stale.go:13). DDL statements are identical and SQL is whitespace-insensitive, so no functional impact; unavoidable in one const.
- [nit] `internal/store/store_test.go`: no task insert/lookup case despite AC1 wording; tasks table has no typed accessors until T4, so only an Exec+scan smoke test was possible. Suggest adding it in T4.

Verified: focused test PASS; `factory gate --item 76 --task 1` PASS (format/lint/test/build); diff touches only the 2 new files (internal/factory untouched); imports are stdlib + blank modernc.org/sqlite only; no os.Exit/debug leftovers; Open/migration machinery verbatim incl. DSN pragmas, SetMaxOpenConns(1), db.Close on migrate failure; migrations count unchanged (12) so existing DBs at user_version 12 won't re-migrate.
