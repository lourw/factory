Verdict: PASS

## AC check
- AC1: ✅ Gate-run rows (RecordGateRun, GateCachePass incl. cache lookup, GateCmd, GateEnv, LastGateRun) live in internal/store/gate.go with error returns; old recordRun/cachedPass are gone (rg finds no callers). runGate/runSetup return (bool, string, error) and propagate store errors; callers: cmdGate/cmdTest die, git.go landFactory returns, scheduler/jobs/merge use r.storeErr(it, "gate", err). Proven by TestRunGateClosedDB (closed db → runGate and runSetup err non-nil; would not even compile against the old signatures) and TestGateStoreErrors (all five methods non-nil err on closed db, plus no-row semantics: (false,nil), sql.ErrNoRows, zero values). `factory test internal/factory/gate_cache_test.go` (runs whole package) and `factory gate --item 77 --task 2` pass; TestGateCache still green, "PASS (cached)" and "no checks configured" strings preserved.

## Findings
- [nit] `internal/factory/cmd_human.go:44`: `err == nil && t > 0` treats a gate_runs row with ts==0 as "no run yet" (old code counted it, possibly listing it as last FAIL). Unreachable in practice since rows are written with now() > 0; only a guard against LastGateRun's (false,0,nil) no-row sentinel.
- [nit] `internal/factory/cmd_gate.go:137`: envForErr is hoisted ahead of the empty-rows check, so runGate now MkdirAll's the cache dir even when no checks are configured (previously env was only built per-check). stdout stays byte-identical; harmless side effect.

SQL is byte-identical to the originals for all five moved queries (GateCmd parameterizes the literal 'setup'/'test_focused' as the packet specified). gateList/gateRows untouched; no do-not-touch files in the diff; no leftover debug code. Size (~132 source lines + 67 store + 67 test across 9 files) matches the packet's estimate once the mandated new file and tests are counted.
