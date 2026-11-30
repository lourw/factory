## Problem
`factory land` dies with "a factory run is active" while `factory run` holds the lock, so landing means stopping the run, which kills in-flight builds (a ~10-minute build was lost this way, run-20261129-214722.log). Instead, `factory land` should hand the land to the active run: write a land request, and the runner lands factory between merges and reports the result back.

## Acceptance criteria
- **AC1**: a land request written by `requestLand` is served by `serveLandRequest`, which runs the given land function, stores its outcome as the land result, and clears the request; `waitLand` then returns that outcome (message on success, an error carrying the failure text on failure)
- **AC2**: `waitLand` returns `errLandTimeout` when nobody serves the request within the timeout, and `errRunEnded` when the run is gone (alive() false) before serving it
- **AC3**: the runner serves a pending land request only when no merge job is running

## Out of scope
- Pushing from the runner: `--push` always runs in the `factory land` process after a successful land.
- Running `factory run` in the background (item 029).

## Assumptions
- Requires item 051 (landFactory) merged.
- Request and result live in the meta table (keys `land_request`, `land_result`); polling every second, timeout 30 minutes.
- If the run ends before serving the request, `factory land` clears the request and lands by itself as today.
