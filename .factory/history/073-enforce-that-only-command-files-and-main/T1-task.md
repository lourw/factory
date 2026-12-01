## Goal
One test globs the package and checks every library file.

## Read first (only these; use the line ranges)
- `internal/factory/exit_test.go`: `exitingCalls` and the three per-file tests

## Do
1. Add `TestOnlyCommandsExit`: `filepath.Glob("*.go")`; skip names ending `_test.go`, starting `cmd_`, or equal to `main.go`; collect `exitingCalls(t, f)` for the rest; `t.Errorf` listing every hit (one per line) if any.
2. Delete `TestStoreGoDoesNotExit`, `TestLibraryGitFilesDoNotExit`, `TestRunnerFilesDoNotExit`.
3. Run the test. For each hit in a file not covered before (e.g. backend.go, inline.go, ui.go, budget.go, errstyle.go, or files added by other items since): switch the call to its `Err` form and return or log the error; if the function is really a command (prints and exits), move it to the matching cmd_*.go file instead.

## Verify
- `factory test internal/factory` (TestOnlyCommandsExit passes), then the full gate.

## Constraints
- ~40 changed lines in exit_test.go, plus at most ~30 lines of straggler fixes. If stragglers need more than that, stop and report which files.
- Don't touch: cmd_must.go wrappers.
