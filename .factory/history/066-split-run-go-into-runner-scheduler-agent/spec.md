## Problem
`internal/factory/run.go` is ~1220 lines holding flag parsing, the scheduling loop, agent process execution, every job, merge/rebase handling, crash recovery and the run summary. Builders working on one concern have to page through all of it, and every run-related change conflicts with every other. This item splits it into focused files by pure moves: no behaviour change, no renames, no edits to function bodies.

## Acceptance criteria
- **AC1**: `internal/factory/run.go` no longer exists; its declarations live unchanged in `runner.go`, `scheduler.go`, `agent.go`, `jobs.go`, `merge.go`, `recover.go` and `cmd_run.go`, and `go test ./...` passes without editing any existing test
- **AC2**: `TestRunnerFilesStaySmall` in `internal/factory/layout_test.go` asserts each of those seven files exists and is at most 400 lines

## Out of scope
- Any behaviour change, rename or signature change (making nextAction pure is the next item).
- Moving code out of other files (store.go, git.go, cmd_*.go).

## Assumptions
- Written against run.go as of 2026-11-29. Items 043-047 and the other required items rewrite parts of run.go first; `factory stale`/refresh re-anchors these packets after they merge. The Do steps name functions, not line numbers, so they stay valid: move whatever the named functions look like by then, plus any new helper that sits next to them and belongs to the same concern (e.g. a retry or rescope job goes to jobs.go).
- Pure moves exceed the 80-line budget in raw diff size but contain no logic changes; that is expected.
