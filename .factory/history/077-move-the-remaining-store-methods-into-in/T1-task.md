## Goal
Move the agent_runs / agent_sessions / running_jobs bookkeeping out of internal/factory/store.go into internal/store as exported error-returning methods. internal/factory keeps thin `*Err` wrappers so no caller changes.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:367-451`: the exact methods to move (`recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `agentSessionsErr`, `runningJob` type, `addRunningJobErr`, `removeRunningJobErr`, `runningJobsErr`, `clearRunningJobsErr`).
- `internal/factory/store.go:63-68`: alias pattern — `type Item = store.Item`; use it for the moved struct.
- `internal/store/store.go:79` (`now`), `:226-228` (`Exec`): helpers already in the store package.
- `internal/factory/backend.go:77` (`agentUsage`): stays in factory; its fields feed the INSERT — read it for exact field names/types.
- `internal/factory/store_err_test.go:30-58`: closed-db test style to copy.

## Do
- Create `internal/store/runs.go` (package store) with moved code, SQL byte-identical:
  - `RecordAgentRun(itemID int, label, agent, model string, secs float64, u AgentUsage) error` where `AgentUsage{Cost, In, Out, CacheRead, CacheCreate float64; Turns int}` mirrors `agentUsage` (check `backend.go:77` for real types; keep them).
  - `AddAgentSession(id string, itemID int, label string) error`, `RemoveAgentSession(id string) error`, `AgentSessions() ([]string, error)`.
  - `type RunningJob struct { ItemID int; Label, Agent string; Started float64 }`.
  - `AddRunningJob(itemID int, label, agent string) (int64, error)`, `RemoveRunningJob(id int64) error`, `RunningJobs() ([]RunningJob, error)`, `ClearRunningJobs() error`.
  Use the store package's own `now()` and `s.db` (legal there).
- In `internal/factory/store.go` replace the moved bodies with delegations, e.g. `func (s *Store) agentSessionsErr() ([]string, error) { return s.Store.AgentSessions() }`, and `recordAgentRunErr` unpacks `agentUsage` into `store.AgentUsage`. Replace the `runningJob` struct with `type runningJob = store.RunningJob`.
- Keep every wrapper's name and signature identical — callers in agent.go, jobs.go, recover.go, scheduler.go must not change.

## Verify
- Add test `TestRunningJobsRoundTrip` in `internal/factory/store_err_test.go`: with `newTestStore(t)` — `addRunningJobErr` returns id > 0; `runningJobsErr` lists it (label/agent match); `removeRunningJobErr` empties it; `clearRunningJobsErr` clears a re-added job. Then `s.db.Close()` and assert `recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `agentSessionsErr`, `addRunningJobErr`, `runningJobsErr`, `clearRunningJobsErr` all return non-nil error (style of `TestStoreWritesReturnErrors`).
- `factory test internal/factory/store_err_test.go` then the full gate.

## Constraints
- Expected size: ~150 changed lines (mostly pure moves) across 3 files. Much bigger → stop and report.
- Plain CLI stdout must not change at all.
- Don't touch: cmd_gate.go, stale.go, cmd_doc.go, backend.go, cmd_must.go, tests other than appending to store_err_test.go.

## Out of scope
- `parseRequires`/`unmetRequires` (T4), gate rows (T2), any cmd_must.go wrapper changes.
