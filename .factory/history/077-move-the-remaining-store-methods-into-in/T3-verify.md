Verdict: PASS

## AC check
- AC2: ✅ PacketRef + Delete/Insert/PacketRefs/UpdatePacketRef live in internal/store/refs.go; GateRow/GateRows in internal/store/gate_rows.go. Classification (classify, parseRefs, blobAt, refBaseErr, newRaw, checkTaskErr logic) untouched in internal/factory/stale.go. factory.Store embeds *store.Store (store.go:68), wrappers delegate; cmd_doc.go wrapper keeps check(err) in command context.

## Evidence
- SQL byte-identical: compared pre-commit stale.go:136-168 / cmd_doc.go:226-244 with refs.go:11-45 and gate_rows.go:11 — DELETE/INSERT/SELECT/UPDATE text, column order, bind order, and `ORDER BY rowid` / `ORDER BY ord, name` all match; UpdatePacketRef binds (raw,start,end,blob,baseCommit,itemID,n,oldRaw) exactly as the old execErr call bound (raw,NewStart,NewEnd,NewBlob,head,itemID,n,r.Raw).
- storeRefsErr sets r.ItemID/TaskN/Blob/Base on the parsed copy before InsertPacketRef; Symbol still comes from parseRefs — same 9 values in same order.
- Four gateRows() call sites (cmd_gate.go:142,215,247; cmd_human.go:32) unchanged; gateRow = store.GateRow alias keeps them compiling.
- TestPacketRefsRoundTrip asserts path/lines/raw/blob/base round-trip, UpdatePacketRef remap visibility via refsErr, and non-nil error after s.db.Close() (factory Store.db and store.Store.db are the same *sql.DB via st.DB(), store.go:101, so the error path is real).
- factory test internal/factory/stale_test.go → PASS; factory gate --item 77 --task 3 → PASS (format, lint, test, build).
- Scope: 5 files, matches the Do list; no changes to cmd_gate.go, history*.go, cmd_pm.go, or schema. Non-test churn ~125 lines, within the ~130 estimate.

## Findings
- [nit] internal/factory/stale_test.go:72: ordering fixture is degenerate — names sort the same way as ords (a/1, b/1, z/2), so TestGateRowsOrder passes even if `ORDER BY ord, name` degraded to `ORDER BY name` (or insertion order). Scenario: a future edit drops the ord key; brief/gate output ordering silently changes and this test stays green. Fix: give a row a name that sorts against its ord (e.g. name 'a' with ord 2).

Not blocking: SQL is byte-identical to the original, so current behavior is correct either way.
