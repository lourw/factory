## Problem
When the `format` gate check fails, the builder has no allowed way to fix it: `gofmt -w` and `cargo fmt` are denied (the policy is to run tools only through factory). In the logs, builders tried the formatter 50+ times, then fixed formatting by hand. One added a temporary test that shelled out to gofmt. A `factory fmt` command that runs a configured `format_fix` gate row keeps the policy and removes those wasted turns.
## Acceptance criteria
- **AC1**: `factory fmt` runs the `format_fix` gate command in the current worktree, prints `PASS format_fix (Ns)` or `FAIL format_fix ... log: <path>` with an excerpt and exits 1 on failure, and dies with `no format_fix configured (factory gate config format_fix '<cmd>')` when unset
- **AC2**: `format_fix` is not run as a gate check: `gateExcluded` returns true for names ending in `_fix`
- **AC3**: shellRule's last line names `factory fmt` as the way to fix formatting; all three agents' generated sections match (TestAgentPromptsListAllowedCommands); templates/init.md asks for a `format_fix` (write-mode formatter) command
## Out of scope
- Setting format_fix for existing projects (the human does `factory gate config format_fix 'gofmt -w .'` / `'cargo fmt --all'` after landing)
- Running fmt automatically inside the gate
## Assumptions
- `factory fmt` takes no arguments and is grouped with `gate`/`test` as an agent command
