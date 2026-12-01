Route scheduler store calls through new *Err store helpers into runner.storeErr:
a failed store is now logged, the scheduler backs off 5s, and 5 consecutive
errors end the run instead of check() exiting the process. The run loop waits
out the backoff rather than treating an idle board as done, and recover,
summary, dryRun and groomCandidate log store errors and return. nextAction,
staleGate and apply move to decision.go and propagate errors.
