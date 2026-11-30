Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/backend.go`: added `shellRule(front string) string` right after `claudeAllowedTools`. It collects each `Bash(<pattern>)` entry's pattern in order (so denied patterns and the `*` wildcard can never appear) and notes whether `Edit` is present, then emits the four-bullet prompt section ending with "\n": allowed-Bash list, the no-`cd`-prefix rule, the edit-only-with-Edit/Write rule (replaced by `- You can't edit files.` when edit is denied) and the tests-only-via-`factory test`/`factory gate` rule. Doc comment notes `TestAgentPromptsListAllowedCommands` (T2) keeps the agents/*.md copies in sync.
- `internal/factory/factory_test.go`: added `TestShellRule` after `TestClaudeAllowedTools`, using two inline frontmatters as specified.
## Tests
- `TestShellRule` in `internal/factory/factory_test.go`: proves the rule lists allowed patterns (`factory *`, `rg *`), never denied ones (`git push`, bare "`*`"), includes the cd / factory test / factory gate rules, swaps the edit bullet for "can't edit files" when `edit: deny`, and ends with "\n".
- `factory test internal/factory/factory_test.go`: PASS. Full gate: PASS.
## Follow-ups
- Packet didn't dictate the empty-allowlist case: when no bash pattern is allowed the first bullet renders `- You can't run Bash commands.` instead of an empty list.
- T2 (injecting the rule into agents/*.md and adding `TestAgentPromptsListAllowedCommands`) is untouched, as scoped.
