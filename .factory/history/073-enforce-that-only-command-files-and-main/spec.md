## Problem
The previous slices moved `die`/`check` and the exiting Store/git wrappers into `cmd_must.go` and switched store.go, the git layer and the runner to `Err` forms, each guarded by a per-file test. New library files added later aren't covered by those lists. One package-wide test should hold the rule: outside `cmd_*.go` and `main.go`, nothing in internal/factory exits the process.

## Acceptance criteria
- **AC1**: `TestOnlyCommandsExit` in `internal/factory/exit_test.go` runs `exitingCalls` on every non-test `.go` file in internal/factory whose name doesn't start with `cmd_` and isn't `main.go`, and passes
- **AC2**: the per-file tests `TestStoreGoDoesNotExit`, `TestLibraryGitFilesDoNotExit` and `TestRunnerFilesDoNotExit` are replaced by `TestOnlyCommandsExit` (no duplicated file lists remain)

## Out of scope
- Transitive exits through cmd_*.go helpers that library code calls (`runGate`, `runSetup`, `recordRun` in cmd_gate.go); moving those into internal/store is a later item.
- internal/tui.

## Assumptions
- Requires the runner store-error item merged (all three per-file tests exist).
