Verdict: PASS

## AC check
- AC2: ✅ readyPlanned(false) is the first statement of activate (run.go:368), so fully-planned backlog items are readied via readyWithoutPlanning (requires moved at run.go:769-781, ready event "ready (readied without planning)" via setStatus, store.go:481-485) and enter the same-pass startable loop. groomCandidate/groomJob untouched, and TestReadyWithoutPlanning plus TestGroomCandidateRespectsFeatureLimit still pass, proving other backlog items groom as before.
- AC3: ✅ TestDryRunReadiesPlannedBacklog asserts the exact line "  <tag> backlog   would ready (no planning)" for the planned item, "would plan" for the spec-less item, and that the planned item's status is still backlog after dryRun. Fails if readyPlanned is dropped from dryRun, if groomed is not marked (groomCandidate would print "would plan" for the first item instead), or if dry mode persisted status. All DB writes in readyWithoutPlanning are !dry-guarded; dry only touches the in-memory groomed map.

Ran: factory test internal/factory/groom_test.go (PASS), factory gate --item 60 --task 3 (PASS: format/lint/test/build), factory test TestDryRunReadiesPlannedBacklog (PASS).

## Findings
- [nit] `internal/factory/run.go:368`: the activate half of AC2 has no dedicated regression test — deleting the one-line r.readyPlanned(false) call would keep every test green (only the dryRun call is test-covered). Scenario: future refactor drops the call; AC2's "readied items start in the same pass, run loop never exits idle" silently regresses. Packet's Verify section only required the dry-run test, so non-blocking. Fix: extend a test to call r.activate() with a fully-planned backlog item and assert it reaches ready/building.

Notes (non-issues, checked): groomed map initialized in newRunner (run.go:99), so no nil-map write; activate is called from the run loop without holding r.mu (run.go:263), so the r.mu.Lock inside readyWithoutPlanning cannot deadlock; readyProblems does not inspect stale "Requires item" spec lines, so dry and real calls cannot diverge on that; scope respected (only run.go + groom_test.go changed, groomCandidate/groomJob untouched, no board/show changes, no debug leftovers).
