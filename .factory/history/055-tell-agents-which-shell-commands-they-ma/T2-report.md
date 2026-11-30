Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/factory_test.go`: added `TestAgentPromptsListAllowedCommands` after `TestShellRule` — for builder/verifier/overseer it reads `agents/factory-<name>.md` from `opencodeFS`, splits frontmatter, and requires the body to end with `"\n" + shellRule(front)`.
- `agents/factory-builder.md`, `agents/factory-verifier.md`, `agents/factory-overseer.md`: appended each file's rendered shell-rule section (preceded by one blank line, copied exactly from the test's wanted output: allowed-Bash list from that file's frontmatter in order, no `cd`-prefix rule, Edit/Write rule — "You can't edit files." for the verifier — and tests-only-via-`factory test`/`factory gate` rule). Frontmatter and numbered steps untouched; `shellRule` untouched.
## Tests
- `TestAgentPromptsListAllowedCommands` in `internal/factory/factory_test.go`: fails if any agents/*.md copy drifts from its rendered shell rule; reproduced the bug first (3 failures printing the wanted blocks), passes after the appends.
- `factory test internal/factory/factory_test.go` passes, including `TestSplitFrontmatter` and `TestBuilderPromptCodeHint`.
## Follow-ups
- None. The test log under `.factory/logs/` was already gone after the failing run, so the appended blocks were derived from each file's frontmatter per the packet's fallback rule; the builder block the test printed matched byte-for-byte (confirmed by the now-passing suffix check on all three files).
