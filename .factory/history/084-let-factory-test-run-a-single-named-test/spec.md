## Problem
`factory test <file>` runs whatever `test_focused` says, with the file path in place of `{}`. In this repo that is `go test ./$(dirname {})`, so an agent can only run a whole package. There's no way to pick one test function, and extra arguments are all quoted as paths. Agents work around it by calling `go test -run X` or `cargo test <name>` directly: 64 denied turns in the logs. Calling the test runner directly would skip the per-slot environment (financi's `CARGO_TARGET_DIR={cache}/target-{slot}`), the compact output and the recorded runs, so factory test should support picking a test instead.
## Acceptance criteria
- **AC1**: `factory test <file> --run <name>` replaces a `{run}` placeholder in test_focused with the shell-quoted name; without `--run`, `{run}` becomes `''`, so the existing whole-file behaviour is unchanged
- **AC2**: `--run` given while test_focused has no `{run}` placeholder dies with `test_focused has no {run} placeholder (factory gate config test_focused '... {run}')` and runs nothing
- **AC3**: the build/verify brief's Verification section shows `factory test <test file> [--run <test name>]` when test_focused contains `{run}`, and templates/init.md documents the `{run}` placeholder
## Out of scope
- Allowing agents to call `go test`/`cargo test` directly
- Changing the gate config of existing projects (the human sets e.g. `go test ./$(dirname {}) -run {run}` after landing)
## Assumptions
- An empty pattern means "all tests" for the common runners (`go test -run ''`, `cargo test ''`), so `''` is a safe default
