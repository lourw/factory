Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/land_request.go`: new land request/result handshake — `landRequestKey`/`landResultKey` constants, `errLandTimeout`/`errRunEnded`, `requestLand` (nonce + clear stale result), `serveLandRequest` (run land fn, capture logf lines + error text as `nonce\nstatus\nlines`, clear request), `waitLand` (poll for matching nonce, return message or error; `errRunEnded` when alive() false, `errLandTimeout` on timeout, clearing the request so the run won't land later).
- `internal/factory/land_request_test.go`: new tests per packet.
## Tests
- `TestLandRequestServed` in `internal/factory/land_request_test.go`: proves serve-then-wait returns the "landed 3" message on success and a "boom"-carrying error on failure, the request is cleared after serving, and serving with no pending request returns false without calling land.
- `TestLandRequestTimeoutAndRunEnded` in `internal/factory/land_request_test.go`: proves `errLandTimeout` (and request cleared) when nobody serves within the timeout, and `errRunEnded` when alive() is false.
## Follow-ups
- None; wiring into cmdLand/runner is the next task (out of scope per packet).
