Verdict: PASS

## AC check
- AC1: ✅ All nine helpers (`setMetaErr`…`refreshItemStatusErr`) exercised on a closed db in `TestStoreWritesReturnErrors` (store_err_test.go:50-83); each `t.Fatal`s on nil error, and an exiting helper would kill the test process. `TestItemStateHelpersReturnErrors` (store_err_test.go:85-100) matches the packet's Verify spec exactly: `refreshItemStatusErr(999)` → `no item '999'`, `normTaskListErr("T1,x")` → contains `bad task ref 'x'`, `normTaskListErr("1, t2")` → `T1,T2`. Not tautological — swallowing an error or a normalization regression fails each assertion.

## Findings
- [nit] `internal/factory/store.go:700` `markRerunErr` can now return an error after some tasks were already reset (old code exited on first failure), so a mid-loop DB failure leaves partial writes. This is inherent to the packet's "return on the first error" instruction, not a deviation; noting only for a future transactional pass.

## Notes
- Scope: 55 changed lines across exactly the three allowed files (cmd_must.go, store.go, store_err_test.go). No callers outside store.go touched; `needsYou` untouched; no `park` residue; no duplicate old-form definitions (single Err form + single wrapper each).
- Wrappers in cmd_must.go:139-149 follow the file's `check` pattern with unchanged signatures; `markRerun` correctly returns `ns` after `check(err)`.
- `featureWorktree`/`gitOut` left as-is per packet; `allVerified(ts)` untouched.
- `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 69 --task 2` PASS (format, lint, test, build).
