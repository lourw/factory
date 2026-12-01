Verdict: PASS

## AC check
- AC2: ✅ `internal/factory/store.go:63,65,68` keep `type Item = store.Item`, `type Task = store.Task`, and the `*store.Store` embed (from T2). All six Err methods are now one-line delegations with the exact packet signatures and the explicit `s.Store.X` selector (store.go:267, 269-271, 338, 340-342, 352-354, 356-358). `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 76 --task 5` PASS (format, lint, test, build) with no test edits (commit stat: 1 file, +6/-35).

## Notes (non-blocking)
- Behavior parity confirmed line-by-line against deleted bodies: `store.Exec` = `db.Exec`; `SetMeta` same upsert SQL; `Item` same trim→id→slug logic and same `no item '%s'` error string; `Items` same query/loop; `ItemsWithStatus` same `WHERE status IN ... ORDER BY priority, id`; `Event` same INSERT and identical `now()` (store.go:79 vs factory store.go:81). Factory's `db` is the embedded store's own connection (`db: st.DB()`, store.go:101), so no split-connection divergence.
- Path rewire is safe: old `setMetaErr`/`itemsWithStatusErr` routed through the factory's `execErr`/`itemsErr`; now they route through the store's equivalents, which are byte-identical to the deleted bodies — no observable change.
- `store_err_test.go` assertions are real (exact error string, error-on-closed-db), not tautological; they would fail if a delegation broke. `execErr`/`itemsErr` have only indirect coverage, but each is a single line to a body identical to the deleted one — no risk worth a test here, and the packet forbade adding tests.
- No leftover imports, no debug code, gofmt clean (gate format).
