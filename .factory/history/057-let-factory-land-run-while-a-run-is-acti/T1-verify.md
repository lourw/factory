Verdict: PASS

## AC check
- AC1: ✅ TestLandRequestServed — asserts serveLandRequest returns true and calls land, land_request is cleared, waitLand returns msg containing "landed 3" with nil err; failure case asserts waitLand's error carries "boom"; no-request case asserts false and land not called. Mutations (skip clear, wrong status branch, ignore nonce) each fail this test.
- AC2: ✅ TestLandRequestTimeoutAndRunEnded — alive-true/20ms gives errors.Is(err, errLandTimeout) plus land_request cleared; alive-false gives errors.Is(err, errRunEnded). Both would fail if the respective branch or the timeout cleanup broke.

Focused test PASS; full gate PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/land_request.go:1-83`: 83 lines vs the ~45 budget. Content matches the packet spec line-for-line (extra lines are doc comments and const/var grouping), so no scope creep — noting only for budget tracking.
- [nit] `internal/factory/land_request_test.go:41`: the served-failure case discards msg (uses `_`); asserting msg also contains "boom" would additionally pin that failure text reaches the message, not just the error. Code already does this.

Non-issue checked: empty land_result → SplitN yields parts[0]=="" which can never equal a numeric nonce; stale results are ignored and requestLand clears them.
