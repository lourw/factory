## Goal
Add the AC1 patterns to each agent's frontmatter `permission.bash` map, regenerate each file's "Shell commands" line, and add a test.
## Read first (only these; use the line ranges)
- `agents/factory-builder.md:1-22`, `agents/factory-builder.md:35-39`: frontmatter and generated section
- `agents/factory-verifier.md:1-20`, `agents/factory-verifier.md:33-37`
- `agents/factory-overseer.md:1-28`, `agents/factory-overseer.md:49-53`
- `internal/factory/backend.go (claudeAllowedTools)`, `(shellRule)`: how frontmatter becomes the allowlist and the generated line
- `internal/factory/factory_test.go:416-443`: TestAgentPromptsListAllowedCommands (the sync check) and TestBuilderCanRemoveFiles (pattern for the new test)
## Do
- In each file, add the AC1 patterns as `"<pattern>": allow` lines inside `bash:` after the existing allow lines, quoted the same way as existing entries. Keep `"*": deny` first and keep the overseer's deny lines last.
- Update the `- Allowed Bash commands, nothing else: ...` line in each file's generated section so it lists exactly the allowed patterns in frontmatter order, backticked and comma-separated (that is what shellRule renders; TestAgentPromptsListAllowedCommands fails with the expected text if you get it wrong; copy its output).
- Add `TestAgentReadOnlyCommands` in internal/factory/factory_test.go next to TestBuilderCanRemoveFiles: for each agent, read `agents/factory-<name>.md` from opencodeFS, take `claudeAllowedTools(front)`, assert every AC1 pattern for that agent is present as `Bash(<pattern>)`; assert the verifier list has no `Edit` and no Bash entry starting with `git add`, `git commit`, `git reset`, `git checkout`; assert the overseer's frontmatter still contains `"git push*": deny` and `"git reset*": deny`.
## Verify
- `factory test internal/factory/factory_test.go`, then `factory gate`.
## Constraints
- ~70 changed lines: 3 agent files plus 1 test. Don't change backend.go, shellRule wording, or any prompt text except the generated "Allowed Bash commands" line.
