## Goal
Finish the split: `runner.go` (type and small helpers), `cmd_run.go` (entry point and live status block), `recover.go` (recovery and summary), and the remaining scheduling code renamed to `scheduler.go`. Add a test that keeps the files small.

## Read first (only these; use the line ranges)
Refs are for this branch at `bc8b54b` (T1+T2 merged); the two newer main commits (`381c992`, `7e0c6bc`) touch neither run.go nor run_test.go, so the ranges survive a rebase onto the factory tip.
- `internal/factory/run.go:22-142`: `maxAgentRetries`, `retroItem`, `runner`, `action`, `newRunner`, `installedVersion`, `tagRe`, `log`, `tag`, `fids`, `startable`, `reload`
- `internal/factory/run.go:144-333`: `// ---- entry`: `runStopSignals`, `cmdRun`, `runLoop`, `execFn`, `reexec`, `fmtElapsed`, `statusLines`, `refresh`
- `internal/factory/run.go:693-831`: `dryRun`, `groomCandidate`, `retroCandidate`, `readyWithoutPlanning`, `readyPlanned`, `stopOnDie` (the planning/dry-run block that overflows scheduler.go; see Constraints)
- `internal/factory/run.go:833-960`: `// ---- recovery & summary`: `recover`, `summary`
- `internal/factory/run_status_test.go:1-50`: small-test style to copy

## Do
1. Same move procedure as before (grep declarations to confirm ranges, `sed -n 'A,Bp' >> new file`, `sed -i 'A,Bd'` bottom-most first; never retype code). Append blocks to a new file in final reading order.
2. `internal/factory/runner.go`: `maxAgentRetries`, `retroItem`, `runner`, `action`, `newRunner`, `tagRe`, `(r *runner) log`, `tag`, `fids`, `startable`, `reload` (run.go:22-88 and 110-142), plus the planning/dry-run block `dryRun`, `groomCandidate`, `retroCandidate`, `readyWithoutPlanning`, `readyPlanned` (run.go:693-822) — scheduler.go does not fit under 400 lines without them (overflow rule below).
3. `internal/factory/cmd_run.go`: `installedVersion` (run.go:90-108), the `// ---- entry` divider through `refresh` (run.go:144-333: `runStopSignals`, `cmdRun`, `runLoop`, `execFn`, `reexec`, `fmtElapsed`, `statusLines`, `refresh`), and `stopOnDie` (run.go:824-831). The reload helpers item 047 added in run.go are `installedVersion`, `execFn`, `reexec`; `shouldDetach`/`detachRun` live in detach.go — don't touch it.
4. `internal/factory/recover.go`: the recovery divider, `recover`, `summary` (run.go:833-960).
5. `git mv internal/factory/run.go internal/factory/scheduler.go` (what's left: the scheduling section, 335-691: `inFlightCount`, `activate`, `freeSlot`, `startFeature`, `mergeRunning`, `maybeServeLand`, `runJob`, `crashedOut`, `agentDied`, `agentAnswered`, `launch`, `nextAction`, `staleGate`, `markRefreshed`, `wasRefreshed`).
6. `go build ./...`: fix imports in every touched file. `gofmt -w internal/factory/*.go`.
7. Add `internal/factory/layout_test.go` with `TestRunnerFilesStaySmall`: for each of `runner.go scheduler.go agent.go jobs.go merge.go recover.go cmd_run.go`, `os.ReadFile` it (tests run in the package dir), count `bytes.Count(b, []byte("\n"))`, and `t.Errorf("%s: %d lines, want ≤ 400", name, n)` when over 400; a missing file fails with `t.Errorf`. Also assert `run.go` does not exist (`os.Stat` returns an error).
8. The one authorized edit to an existing test: `internal/factory/run_test.go:67` — `TestNoParkInRunner` reads `"run.go"` by filename and fatals once the rename removes it; change that string to `"scheduler.go"` (the runner code it scans now lives there). Nothing else in existing tests.

## Verify
- Add test `TestRunnerFilesStaySmall` in `internal/factory/layout_test.go` as above.
- `factory test internal/factory` passes with no edits to existing tests except the one-word rename at run_test.go:67, then the full gate.

## Constraints
- ~580 moved lines plus a ~25-line test; 0 logic lines changed.
- The 400-line limit stands. The scheduling section alone is 497 lines at this tip, so the planning/dry-run block goes to runner.go per the overflow rule: expected sizes ~245 runner.go, ~230 cmd_run.go, ~135 recover.go, ~372 scheduler.go. If scheduler.go is still over 400 after the split, also move `markRefreshed` and `wasRefreshed` to runner.go rather than raising the limit.
- Don't touch: agent.go, jobs.go, merge.go (except imports), any non-run file, and existing tests (except run_test.go:67 per Do step 8).

## Out of scope
- Making nextAction pure, deduplicating the missing-packet scan (next item).

## Assumptions
- DECIDED: scheduler.go overflow goes to runner.go as one contiguous block (dryRun, groomCandidate, retroCandidate, readyWithoutPlanning, readyPlanned) — the packet's own overflow precedent, least surprising and one clean sed move; the old "move dryRun and groomCandidate" fallback leaves scheduler.go at ~455 lines and can no longer pass the test.
- DECIDED: stopOnDie goes to cmd_run.go (it is cmdRun's die-safety defer); maxAgentRetries and retroItem go to runner.go with the runner type they key.
- DECIDED: run_test.go's `"run.go"` becomes `"scheduler.go"` rather than dropping the file from TestNoParkInRunner, preserving the test's intent (runner code calls no .park()).
