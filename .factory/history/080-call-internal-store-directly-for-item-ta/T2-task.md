## Goal
Delete the seven agent-session/running-job forwarders and call the embedded store methods.
## Read first (only these; use the line ranges)
- `internal/factory/store.go (addAgentSessionErr)` through `(clearRunningJobsErr)`: pure forwarders; keep `type runningJob = store.RunningJob`
- `internal/factory/cmd_must.go (agentSessions)`, `(addRunningJob)`, `(runningJobs)`, `(removeRunningJob)`, `(clearRunningJobs)`, `(addAgentSession)`: exiting forms that call the Err wrappers
## Do
- Rewrite call sites (agent.go, jobs.go, recover.go, runner.go, cmd_must.go, tests): addAgentSessionErr→AddAgentSession, removeAgentSessionErr→RemoveAgentSession, agentSessionsErr→AgentSessions, addRunningJobErr→AddRunningJob, removeRunningJobErr→RemoveRunningJob, runningJobsErr→RunningJobs, clearRunningJobsErr→ClearRunningJobs. Find them with `rg -nw <name> internal/factory`.
- Delete the seven wrappers.
- Extend T1's layering test (or add `TestNoJobForwarders` beside it) to fail if any of the seven is defined as a method.
## Verify
- `factory test internal/factory/layering_test.go`, then `factory gate`.
## Constraints
- ~55 one-line call-site edits plus deletions. Leave recordAgentRunErr alone.
