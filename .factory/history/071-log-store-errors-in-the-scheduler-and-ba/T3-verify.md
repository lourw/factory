Verdict: PASS

## AC check
- AC3: ✅ TestRecoverAndSummaryLogStoreErrors (run_store_err_test.go:61) closes s.db, calls r.recover() and r.summary(), then asserts the log file contains "store error (recover" and "summary:". Non-tautological: the exiting store forms (check→die panic, cmd_must.go:17) would crash the test, and silently skipping errors would miss both log substrings. The "== summary" header has no trailing colon, so "summary:" only matches the error-log lines. focused `factory test` and full `factory gate --item 71 --task 3` PASS.

## Packet conformance
- recover(): uses clearRunningJobsErr/agentSessionsErr/itemsWithStatusErr/execErr/setStatusErr/itemErr; per-item errors → storeErr + continue; list-query failure → return. r.reload gone from recover.go.
- summary(): all four itemsWithStatusErr errors → r.log("summary: %v", err) and section skipped; no storeErr calls (run ending). factoryConflict()/meta() ignore scan errors, so summary stays safe on closed DB.
- dryRun(): prints `error: <err>` for failed list queries and nextAction, continues.
- groomCandidate(): backlog error → storeErr + return Item{}, false.
- Constraints honored: diff touches only recover.go, runner.go, run_store_err_test.go; jobs.go/merge.go/agent.go/integration.go untouched.

## Findings
- [nit] `internal/factory/runner.go:180`: if the inFlight query fails, `free := r.slots - len(inflight)` uses len(nil)=0, so dry run can print "would start" lines overestimating free slots. Scenario: closed DB, `factory run --dry` prints error then claims all slots free. Command-like path, packet said continue; cosmetic. Fix: skip the free computation/ready section when the query errored.
- [nit] dryRun and groomCandidate error branches have no tests; packet only required TestRecoverAndSummaryLogStoreErrors, so not blocking.

Remaining exiting-form calls in runner.go:263-278 live in readyWithoutPlanning — outside T3's scope.
