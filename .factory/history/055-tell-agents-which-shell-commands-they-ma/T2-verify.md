Verdict: PASS

## AC check
- AC1: ✅ `TestAgentPromptsListAllowedCommands` (internal/factory/factory_test.go:368-380) placed right after `TestShellRule`, exactly as the packet specifies. It is not tautological: `want := shellRule(front)` is computed at runtime from each file's own frontmatter and compared against the static body via `strings.HasSuffix(body, "\n"+want)`. The test fails if the appended section is removed or edited (suffix mismatch), if the frontmatter bash list changes without updating the body (want changes), or if frontmatter is lost (want becomes "You can't run Bash commands.", which no body ends with).
- `factory test internal/factory/factory_test.go`: PASS.
- `factory gate --item 55 --task 2`: PASS (format, lint, test, build).
- Manual cross-check of all three appended blocks against `claudeAllowedTools`/`shellRule` (backend.go:345-372): builder, verifier, and overseer blocks match their frontmatter exactly — pattern order, backticks, `"*"` and deny entries (`git push*`, `git reset*`) excluded, `edit: allow` → Edit/Write line for builder/overseer, `edit: deny` → "You can't edit files." for verifier. Blank line precedes each block, satisfying the `"\n"+want` suffix.

## Constraints
- 32 added lines across 4 files (budget ~45). No frontmatter touched, no numbered steps touched, `shellRule` wording unchanged, install.go / `agentCmdTemplate` untouched.

## Findings
- None.
