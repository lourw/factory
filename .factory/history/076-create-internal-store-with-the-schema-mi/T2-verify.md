Verdict: PASS

## AC check
- AC2 (T2 slice): ✅ `type Item = store.Item` / `type Task = store.Task` (internal/factory/store.go:63,65); `Store` embeds `*store.Store` keeping `db`/`root` at depth 0 (store.go:67-71); `openStoreErr` delegates to `store.Open` with `db: st.DB()` (store.go:96-102). `go test ./...` green: `factory gate --item 76 --task 2` PASS (format, lint, test, build); focused passes: TestOpenStoreErrMissingDB (proves store.Open returns the same "no factory db in" error and nil store), TestV1Migration (proves store.Open's migrate path yields user_version == len(migrations) and migrates v1 rows), store_test.go. Commit 716b54f5 touches only internal/factory/store.go (+7/−27); no *_test.go edited.
  - AC2's "Err methods delegate to the embedded methods" clause is NOT in this commit (Err-method bodies kept byte-identical per the packet's explicit "Out of scope: T5, T6"; `factory show 76` lists T5/T6 still open). Judged against the packet, deferring it is correct here; AC2 is only fully met after T5/T6.

## Findings
- [nit] `internal/factory/factory_test.go:637`: TestV1Migration's "migrated v1 schema == fresh schema" comparison is now tautological for schema drift — both `old` and `fresh` open through `store.Open`, so a table missing from store.schema (e.g. packet_refs, whose only factory test touchpoint is the closed-db checkTaskErr at store_err_test.go:98) would pass both sides of the DeepEqual. Not a T2 bug: store.schema + migrations 2-12 are byte-identical to factory's `schema + refsSchema` + migrations (verified by word-diff), so behavior is unchanged; note for the T5/T6 cleanup slice when duplicated schema/tests go away.
- [nit] The brief's AC2 line conflates T2+T5+T6 scope; task title and packet scope match the diff. Consider slicing the AC wording so per-task verify isn't ambiguous.

Checked: no `&Store{` positional literals remain (store.go:101 is the only composite literal, keyed); store.Open closes db on migrate failure exactly as the old openStoreErr did; scope within ~35-line budget; gofmt/lint clean via gate; no CLI output changes; no leftover debug code.
