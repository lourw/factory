Verdict: PASS

## AC check
- AC1: ✅ For T1's slice. agent_runs/agent_sessions/running_jobs rows are now read/written only via internal/store/runs.go error-returning methods; factory wrappers are pure delegations with unchanged names/signatures (store.go:369-414), and `type runningJob = store.RunningJob` is an alias so callers (agent.go, jobs.go, recover.go, scheduler.go) are untouched (diff touches only the 3 packet files). `TestRunningJobsRoundTrip` proves add/list/remove/clear round-trip and, after `s.db.Close()`, that all seven wrappers return non-nil errors — it would fail if any wrapper swallowed an error or moved SQL broke. `TestStoreWritesReturnErrors`/`TestStoreListsReturnErrors` (closed db) and factory_test.go:312 column assertions cover RecordAgentRun's byte-identical SQL. The AC's gate-run rows / gate cache lookup / `runGate`-returns-error clauses are NOT implemented (cmd_gate.go:135,141 still use s.exec/s.db.QueryRow; runGate returns (bool,string)) — the packet explicitly places gate rows in T2 and forbids touching cmd_gate.go, so this is deferred scope, not a T1 failure.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/store/runs.go:11`: `RecordAgentRun` takes an extra `tools string` param not in the packet's signature. Necessary: the packet also required byte-identical SQL, which includes the tools column; the packet signature was incomplete. Correct as built.
- [nit] `internal/store/runs.go:5-6`: `AgentUsage` declares `In, Out, CacheRead, CacheCreate, Turns int` while the packet's inline text said float64. Matches real `agentUsage` at backend.go:77-80, which the packet instructed to preserve. Correct as built.

Verified: `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 77 --task 1` PASS (format, lint, test, build). No stdout changes (pure delegation move), no leftover debug code, no scope creep.
