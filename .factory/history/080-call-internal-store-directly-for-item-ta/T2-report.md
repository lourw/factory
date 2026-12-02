Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: deleted the seven forwarders `addAgentSessionErr`, `removeAgentSessionErr`, `agentSessionsErr`, `addRunningJobErr`, `removeRunningJobErr`, `runningJobsErr`, `clearRunningJobsErr`; kept `type runningJob = store.RunningJob`; left `recordAgentRunErr` alone
- `internal/factory/cmd_must.go`: the six exiting wrappers (`agentSessions`, `addRunningJob`, `runningJobs`, `addAgentSession`, `removeRunningJob`, `clearRunningJobs`) now call the embedded store methods directly
- `internal/factory/agent.go`, `runstatus.go`, `recover.go`: rewrote every `x.<wrapper>(` call site to the embedded method (`AddAgentSession`, `RemoveAgentSession`, `AgentSessions`, `AddRunningJob`, `RemoveRunningJob`, `RunningJobs`, `ClearRunningJobs`); no behaviour change
- `internal/factory/store_err_test.go`: call sites and assertion messages updated to the embedded method names
- `internal/factory/layering_test.go`: added `TestNoJobForwarders`, mirroring T1's `TestNoItemTaskForwarders`, which scans every non-test .go file in the package dir and fails if any of the seven forwarder method definitions reappears
## Tests
- `TestNoJobForwarders` in `internal/factory/layering_test.go`: proves none of the seven forwarders is defined as a method on the package Store; written first and seen failing against the wrappers, passes after deletion
- Full package tests via `factory gate`: proves the rewritten call sites (including the closed-db error tests in store_err_test.go) still behave identically
## Follow-ups
- none
