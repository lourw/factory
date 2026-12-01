## Problem
After the scheduler slice, the job code still calls the exiting Store wrappers: jobs.go (plan, groom, build, verify, judge, refresh, failRound, blockAndPark), merge.go, integration.go and the agent bookkeeping in agent.go (sessions, running jobs, usage). A failed write inside any job exits `factory run`, killing every other running agent. Jobs should log the store error through `storeErr` (which backs the scheduler off) and return, leaving the item for the next pass; bookkeeping errors around an agent process should be logged without aborting the agent.

## Acceptance criteria
- **AC1**: with the database closed, `r.failRound(it, t, "x", true)` returns without exiting and the run log contains `store error`
- **AC2**: with the database closed, `r.agent(...)` still runs the agent command and returns its parsed return block (`alive` true); session/running-job/usage bookkeeping failures are only logged
- **AC3**: `TestRunnerFilesDoNotExit` in `internal/factory/exit_test.go` runs `exitingCalls` on runner.go, scheduler.go, agent.go, jobs.go, merge.go, recover.go and integration.go and finds nothing

## Out of scope
- Helpers in cmd_gate.go other than `envFor` (`runGate`, `recordRun`, `runSetup` still use exiting wrappers transitively; they move into internal/store later).
- Behaviour on success paths: log text and transitions stay identical.

## Assumptions
- Requires the scheduler store-error item merged (`storeErr`, `backingOff`, Err-form scheduler).
- Written against current code; after items 043-046 jobs.go may have retry/rescope jobs and `needsYou` instead of `park`. Convert every store-writing call in these files to its `Err` form the same way.
