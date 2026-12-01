Verdict: PASS

## AC check
- AC1: ✅ runGate (cmd_gate.go:135) returns store errors from envForErr/GateCachePass/RecordGateRun with no os.Exit inside it; TestRunGateClosedDB (gate_cache_test.go:60-69) fails if runGate/runSetup swallow errors on a closed db; closed-db error tests for agent-run/session/running-job/gate-run bookkeeping in store_err_test.go:35-207; GateCachePass returns (bool, error) (internal/store/gate.go:16). Scope note: raw aggregate/other reads remain in factory (merge.go:217, cmd_gate.go:392/435/450/471, history.go:89/188, cmd_pm.go:196) — the explicit subject of T5-T7 per the issue plan, not owned by T4.
- Packet (T4 itself): ✅ ParseRequires/UnmetRequires at internal/store/store.go:312/345 after Event, before the task section; bodies byte-identical to the originals except the signature line (verified via git diff --no-index of extracted bodies against 5c21de5^); error strings `bad required item id %q`, `item %d cannot require itself`, `no item %d` byte-identical; one-line delegating wrappers keep identical signatures and doc comments (internal/factory/store.go:286-295); waitingNote untouched; 3 files, 64+/43- (≤ ~90); no forbidden files touched.
- Tests: ✅ `factory test internal/factory/requires_test.go` PASS (dedupe/sort, self-id, unknown-id, unmet ordering unchanged); TestParseRequiresStoreMethod asserts `"1,3", nil` from `s.Store.ParseRequires(0, " 3,1,1 ")` — fails on dedupe/sort/export regression, not tautological; full `factory gate --item 77 --task 4` PASS (format/lint/test/build); worktree clean at 5c21de5.

## Findings
- none blocking.
- [nit] AC1 here is the issue-level criterion inherited from T1/T2 (it describes bookkeeping/gate rows, not the requires-helpers move); its "only through internal/store" clause becomes literally true for the remaining raw aggregate queries only after T5-T7 (where TestOnlyStoreGoTouchesDB is planned).
