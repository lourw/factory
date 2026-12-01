## Problem
The scheduler (scheduler.go, recover.go, cmd_run.go after the split) calls the exiting Store wrappers, so one failed query (for example SQLITE_BUSY past the busy timeout) exits `factory run` mid-flight, orphaning the running agent jobs. With the Store `Err` forms in place, the scheduler should log the error, pause launching for a few seconds and try again, and only give up (stop launching and end the run normally) after repeated failures.

## Acceptance criteria
- **AC1**: with the database closed, `r.activate()` and `r.launch()` return without exiting, the run log contains `store error`, and `r.backingOff()` is true for the next 5 seconds; the main loop launches nothing while backing off and waits out the backoff instead of ending when no job is running
- **AC2**: after 5 consecutive store errors the runner sets `stopping` and logs `stopping: 5 store errors in a row`; a successful scheduling pass resets the count
- **AC3**: `r.recover()` and `r.summary()` with the database closed log a store error and return instead of exiting

## Out of scope
- Jobs, merge and agent code (next item).
- Retrying individual queries; the scheduler simply tries again on its next pass.

## Assumptions
- Requires the pure-nextAction item (decision, apply in scheduler.go) and the git-layer error item (`mainBranchErr`, `ensureIntegrationErr`, `acquireRunLockErr`, `checkTaskErr`) merged.
- Backoff is a fixed 5s (`storeBackoff`), limit 5 (`maxStoreErrors`); no config knob.
- Written against current code; after items 043-046 the park-like calls in scheduler/recover may be `needsYou` or a rescope helper. Convert whatever store-writing calls are there to their `Err` forms.
