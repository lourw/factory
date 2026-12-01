Verdict: PASS

## AC check
- AC2: ✅ Store embeds *store.Store (internal/factory/store.go:67-71) with type aliases `Item = store.Item` / `Task = store.Task` (store.go:63,65). All four methods are pure delegations: setStatusErr→SetStatus (453-455), taskErr→Task (496), tasksErr→Tasks (498), putDocErr→PutDoc (612-614). Gate (format/lint/test/build) PASS; focused store_err tests PASS fresh. Commit touches only internal/factory/store.go (4+/45-), no test edited.

Behavioral equivalence vs deleted bodies (packet STOP condition) — verified line-by-line, no differences:
- SetStatus (internal/store/store.go:357-372): same statuses guard and `bad status '%s' (one of: %s)` message (statuses lists identical, factory:48 vs store:18), same unchanged-status early return (nil, no event), same UPDATE SQL and event msg build. Deleted body's s.execErr/s.eventErr are themselves pure delegations (factory store.go:269-271, 356-358) to Store.Exec/Event.
- Task (store.go:328-338): identical; taskRe (`^[Tt]?(\d+)$`), taskCols, scanTask, taskNErr, fid (`%03d`) all identical across packages, so `no task T%d in %s` is unchanged.
- Tasks (store.go:340-355): identical.
- PutDoc (store.go:388-393): identical SQL incl. ON CONFLICT clause and arg order.
- No db-handle swap: factory Store.db = st.DB() (factory store.go:101), the embedded store's own handle.

Test adequacy: store_err_test.go asserts taskErr exact string "no task T9 in 001" (:19), setStatusErr bad-status prefix + status unchanged (:22-26), tasksErr/putDocErr error paths (:36,:62); happy paths run through status-transition/task/docs tests in the full suite. Not tautological — wrong delegation target or altered message fails them.

## Findings
- [nit] `internal/factory/store.go:453,612`: setStatusErr/putDocErr use 3-line bodies while the packet example showed one-line form (taskErr/tasksErr use it). Cosmetic only; signatures, semantics and gofmt unaffected.
