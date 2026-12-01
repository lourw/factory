Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/runs.go` (new): moved agent_runs / agent_sessions / running_jobs bookkeeping into package store as exported error-returning methods — `RecordAgentRun`, `AddAgentSession`, `RemoveAgentSession`, `AgentSessions`, `AddRunningJob`, `RemoveRunningJob`, `RunningJobs`, `ClearRunningJobs` — plus `AgentUsage` (mirrors `agentUsage` real types: Cost float64; In, Out, CacheRead, CacheCreate, Turns int) and `RunningJob`. SQL byte-identical; uses the package's own `now()` and `s.db`.
- `internal/factory/store.go`: replaced the moved bodies with thin delegations keeping every wrapper name/signature (`recordAgentRunErr` unpacks `agentUsage` into `store.AgentUsage`); `runningJob` is now `type runningJob = store.RunningJob`. No callers touched.
- `internal/factory/store_err_test.go`: appended `TestRunningJobsRoundTrip`.
## Tests
- `TestRunningJobsRoundTrip` in `internal/factory/store_err_test.go`: add/list/remove/clear round trip through the wrappers (id > 0, label/agent match, empties after remove and clear), then on a closed db asserts `recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `agentSessionsErr`, `addRunningJobErr`, `runningJobsErr`, `clearRunningJobsErr` all return non-nil errors. Written first; passed pre-refactor (pure move) and post-refactor.
- `factory test internal/factory/store_err_test.go`: PASS. `factory gate --item 77 --task 1`: PASS (attempt 1).
## Follow-ups
- Packet's `RecordAgentRun` sketch omitted the `tools string` parameter; the byte-identical INSERT writes the tools column, so the method takes `tools string` after `u AgentUsage`. Wrapper signature unchanged, so callers are unaffected.
- AC1's gate-run rows / `runGate` error return are T2 ("gate rows (T2)" is explicitly out of this packet); not touched.
- `execErr` was a pass-through to `Store.Exec`, so using `s.db.Exec` in package store preserves semantics exactly.
