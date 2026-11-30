Verdict: PASS

## AC check
- AC2: ✅ `TestShellRule` (factory_test.go:345) asserts allowed patterns `` `factory *` ``/`` `rg *` `` render, denied `git push` and bare `` `*` `` do not, the cd-prefix rule, `factory test`/`factory gate`, `Edit/Write` present with edit:allow, replaced by "can't edit files" with edit:deny, and trailing "\n". Mutation-checked: removing the cd line or leaking denies would fail. `shellRule` derives everything from `claudeAllowedTools`, so prompt and enforced allowlist cannot diverge.

## Verification run
- `factory test internal/factory/factory_test.go` → PASS
- `factory gate --item 55 --task 1` → PASS (format, lint, test, build)

## Findings
- [nit] `internal/factory/backend.go:359`: the `len(allowed) == 0` branch ("You can't run Bash commands.") is beyond the packet's "exactly this shape" spec. Defensible (avoids an empty allowlist line) and untested; harmless.

## Notes
- Scope: 2 files, 57 insertions — within ~50-line budget; `claudeAllowedTools`, `agentCmdTemplate`, agents/*.md untouched. Placement and doc comment (mentioning `TestAgentPromptsListAllowedCommands`) match the packet. No debug code, no tautological assertions. Literal-`*`-allow exclusion is pre-existing `claudeAllowedTools` behavior the packet told the builder to build on, not a new bug.
