## Problem
`cmdLand` (internal/factory/git.go) does all of its work inline and exits the process with `die` on every failure. A running `factory run` will need to land factory itself (next items), which it can only do if landing is a function that reports failures as errors and writes its messages through a log function instead of stdout. This item is a pure refactor: `factory land` behaves exactly as before.

## Acceptance criteria
- **AC1**: `landFactory(s, logf)` fast-forwards main to the factory branch, returns nil, and reports the "main → <sha> (N commit(s) landed)" line through logf
- **AC2**: `landFactory` returns an error (and does not exit the process) when there is no `factory` branch

## Out of scope
- Landing while a run is active (separate item).
- Any change to the messages, the --push handling, or the active-run check in cmdLand.

## Assumptions
- `git(...)` helper calls inside the body may still exit on unexpected git errors; only the explicit `die(...)` calls become returned errors.
