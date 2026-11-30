Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `maybeServeLand` (skips while `mergeRunning()`, otherwise serves a pending land request by syncing factory onto main via `syncFactory` then `landFactory`, logging to both the run log and the request's logf; never pushes). In `runLoop`, the 1s ticker is now always created (moved out of the `if r.live != nil` block) and `r.maybeServeLand()` is called at the top of every loop iteration, before the stopping check. Added `errors` import.
- `internal/factory/git.go`: `cmdLand` no longer dies when a run is active — it prints a queued message, calls `requestLand` + `waitLand` (30m timeout, 1s poll, alive = run still active); on `errRunEnded` it falls through to landing directly, on other errors it dies, on success it prints the served message and skips the direct `landFactory` via `landed`. The `--push` block still runs afterwards in this process in both cases. Added `errors` import.
- `internal/factory/land_request_test.go`: added `TestMaybeServeLandSkipsWhileMerging`.
## Tests
- `TestMaybeServeLandSkipsWhileMerging` in `internal/factory/land_request_test.go`: proves `maybeServeLand` returns false and leaves `land_request` pending while a merge job is running (written first; failed as a build failure before the change, passes after).
- `factory test internal/factory/land_request_test.go`: PASS. Full gate `factory gate --item 57 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- Serving path (sync + landFactory inside a live run) is not unit-tested per the packet: it needs a real factory worktree; e2e coverage would be a separate item.
- AC1/AC2 (board display of pending land requests) and landing when factory conflicts with main remain out of scope per the packet.
