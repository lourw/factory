## Goal
A pure function `shellRule(front string) string` that turns an agent's frontmatter permission block into a short prompt section telling the agent which Bash commands it may run and how to edit and test.

## Read first (only these; use the line ranges)
- `internal/factory/backend.go:292-339` (`claudeAllowedTools`): gives `Bash(<pattern>)` entries for allowed bash patterns, plus `Edit`/`Write` when edit is allowed
- `internal/factory/factory_test.go:302-345` (`TestClaudeAllowedTools`): test style to copy

## Do
1. Test first: in `internal/factory/factory_test.go`, after `TestClaudeAllowedTools`, add `TestShellRule` using two inline frontmatters (not the embedded agents):
   - `front := "permission:\n  edit: allow\n  bash:\n    \"*\": deny\n    \"factory *\": allow\n    \"rg *\": allow\n    \"git push*\": deny\n"`
   - assert `shellRule(front)` contains "`factory *`", "`rg *`", "Edit/Write", "cd", "factory test", "factory gate"; does NOT contain "git push" or "`*`" on its own (check `!strings.Contains(got, "`*`")`).
   - a second front with `edit: deny`: the result does not contain "Edit/Write" and does contain "can't edit files".
   - assert `shellRule(front)` ends with "\n".
2. Add `shellRule` in `backend.go`, right after `claudeAllowedTools`. Build it from `claudeAllowedTools(front)`: collect each `Bash(x)` entry's `x` in order, and note whether `Edit` is present. Return exactly this shape (one line per item, ending with "\n"):
   ```
   ## Shell commands (generated from the permission list; keep in sync)
   - Allowed Bash commands, nothing else: `factory *`, `rg *`, ...
   - Run commands from your working directory as-is; never prefix them with `cd <dir> &&` or `cd <dir>;`.
   - Edit files only with the Edit/Write tools, never with redirection, heredocs, `sed -i` or scripts. Batch independent edits in one turn.
   - Run tests and checks only via `factory test <file>` and `factory gate`, never by calling the test runner, formatter or linter directly.
   ```
   When `Edit` is absent, replace the third bullet with `- You can't edit files.`
3. Add a doc comment: it renders the allowlist for the agent prompt; `TestAgentPromptsListAllowedCommands` keeps the agents/*.md copies in sync (that test arrives in T2; mention the name anyway).
4. `factory test internal/factory/factory_test.go` must pass.

## Verify
- Add test `TestShellRule` in `internal/factory/factory_test.go`
- `factory test internal/factory/factory_test.go` must pass, then the full gate

## Constraints
- Expected size: ~50 changed lines across 2 files. If it's much bigger, stop and report.
- Don't touch: `claudeAllowedTools`, `agentCmdTemplate`, agents/*.md, install.go

## Out of scope
- Putting the rule into the agent files (T2)
