Status: done
Gate: PASS (format, lint, test, build)

## Changed
- `internal/factory/run_inproc_test.go`: added an explicit `testing.Short()` skip at the top of
  `TestRunMergesTwoTaskFeature`. AC1's "the test skips under `-short`" is now stated in T2's own
  file instead of only inheriting it from `newRunRepo`, so the criterion is checkable where the
  test lives and survives helper changes. No other change; round 1's test body is unchanged and
  `run.go` / `stub-agent.sh` were not touched.

## Tests
- `TestRunMergesTwoTaskFeature` in `internal/factory/run_inproc_test.go`: proves a ready 2-task
  feat/core item goes through the real in-process `cmdRun(parseArgs([]string{"--slots","1"}))`
  loop with `test/e2e/stub-agent.sh` to `status: merged`, both tasks `verified`, exactly one
  commit on `factory` (`git rev-list --count main..factory` = 1) whose subject is
  `feat(core): Two tasks`, that the squash carries `feature-<id>.txt` with both T1 and T2 and the
  item history under `.factory/history/`, and that `main` did not move.
- `factory test internal/factory/run_inproc_test.go` -> `PASS test_focused (3s)`; uncached
  (log 20261130-084829: `ok factory/internal/factory 1.463s`, no "(cached)"), so the test really
  ran rather than skipping.
- Negative check (mutation, reverted): replacing the squash-subject comparison with a wrong
  literal made the test fail with `run_inproc_test.go:42: factory HEAD subject = "feat(core): Two
  tasks", want ...`, which proves the body executes (no silent skip) and that the merge
  assertions bite. The same run's captured scheduler log shows the happy path end to end:
  `build T1 -> done, gate PASS` / `verify T1 -> PASS` / `build T2 -> done, gate PASS` /
  `verify T2 -> PASS` / `judge -> merge` / `squashed into factory: feat(core): Two tasks`.
- `factory gate --item 59 --task 2` -> GATE: PASS (format, lint, test, build).

## Follow-ups
- The blocking finding was "[blocking] verifier returned no VERDICT block": that is a verifier-side
  failure, not a code defect. No code finding accompanied it and a re-check of AC1 against the
  round-1 deliverable found nothing missing, so this round only hardened the skip guard and
  re-ran the evidence above. The verifier will need to be re-run to produce its verdict.
- Use `factory test internal/factory/run_inproc_test.go` for this task. `factory test
  internal/factory` expands the configured test_focused (`go test ./$(dirname {})`) to
  `go test ./internal`, which matches no test files and passes vacuously (same note T1 raised).
- `-short` behaviour was confirmed by reading the guard, not by running it: `factory test` cannot
  forward flags (`-count=1`, `-short`) and `go test` directly is denied in the builder sandbox.
- Out of scope, not done: needs-you / verify-fail / conflict paths, `land`, and the
  merge-msg-body assertion `test/e2e/run.sh:66` makes (AC1 does not ask for it).
- Package tests share one global run-log writer, so a failing test's stdout interleaves other
  tests' scheduler lines; `newestRunLog`'s tail in the failure message is the reliable part.
