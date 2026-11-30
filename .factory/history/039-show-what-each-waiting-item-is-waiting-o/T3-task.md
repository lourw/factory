## Goal
The gate fails after merging the latest factory into this feature. Make the feature work together with what came in.

## What came in
feat(cli): Add styleLogLine to color plain run-log lines
feat(cli): Add factory attach to follow the active run's log
refactor(run): Merge --features into --slots with a default of 2
fix(run): Count backlog planning against the --features limit

README.md                              |   9 +++---
 internal/factory/attach.go             |  80 ++++++++++++++++++++++++++++++++++++++++++++++++++++
 internal/factory/attach_test.go        | 111 +++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++
 internal/factory/groom_test.go         |  31 +++++++++++++++++++--
 internal/factory/history_stage_test.go |   2 +-
 internal/factory/main.go               |   3 +-
 internal/factory/requires_test.go      |   2 +-
 internal/factory/run.go                |  47 +++++++++++++++++++------------
 internal/factory/run_status_test.go    |   4 +--
 internal/factory/run_summary_test.go   |   2 +-
 internal/factory/store.go              |   2 +-
 internal/factory/ui.go                 |  40 ++++++++++++++++++++++++++
 internal/factory/ui_test.go            |  32 +++++++++++++++++++++
 test/e2e/budget.sh                     |   2 +-
 test/e2e/claude.sh                     |   2 +-
... (7 more lines)

## Gate failures
PASS format (0s)
FAIL lint (1s) log: .factory/logs/20261129-224105-2646813/lint.log
  | # factory/internal/factory
  | # [factory/internal/factory]
  | vet: internal/factory/requires_test.go:104:23: too many arguments in call to newRunner
  | 	have (*Store, number, number)
  | 	want (*Store, int)
FAIL test (0s) log: .factory/logs/20261129-224105-2646813/test.log
  | 7: FAIL	factory/internal/factory [build failed]
  | 8: ok  	factory/internal/tui	(cached)
  | 9: FAIL
PASS build (0s)
GATE: FAIL (lint, test)

## Do
- Fix the feature so the gate passes with these changes.
- Keep these changes: don't revert them; keep the feature's ACs working.

## Verify
- `factory gate`
