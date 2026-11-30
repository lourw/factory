## Problem
`nextAction`, `buildJob`, `verifyJob`, `judgeJob`, `mergeJob` and `recover` (`internal/factory/run.go` ~399-1164) are only exercised by `test/e2e/*.sh`, which the gate doesn't run (gate: go mod download, gofmt, go vet, go test ./..., go build). A regression in the scheduler passes the gate. Bring a run-to-merge path and the `nextAction` decision table into `go test`.

## Acceptance criteria
- **AC1**: `go test ./internal/factory -run TestRunMergesTwoTaskFeature` takes a ready 2-task feature through in-process `cmdRun` with `test/e2e/stub-agent.sh` to `merged`, leaving exactly one squash commit `feat(core): <title>` on the `factory` branch; the test skips under `-short`
- **AC2**: a table test of `nextAction(it, true)` covers the plan, build, verify, fix, judge, merge and park branches

## Out of scope
- Porting the other e2e scripts (conflict resolve, land, stale, rerun, budget).
- Adding the e2e scripts to the gate.
- Changing any non-test code.

## Assumptions
- The stub agent calls `factory ...` as a subprocess, so the test builds the binary once (`go build -o <tmp>/factory ./cmd/factory` from the repo root, `../..` relative to the package dir) and puts that dir on PATH. `runner.exeDir` (the test binary's dir) is prepended to the agent PATH but holds only `factory.test`, so lookup falls through to the built binary.
- Items 044/045/046 (rescope / remove parked) will update the park-branch expectations in the `nextAction` table test when they land.
- Uses Go 1.27 `t.Chdir` because `cmdRun` finds the store from the cwd.
