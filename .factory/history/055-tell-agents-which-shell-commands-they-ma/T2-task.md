## Goal
Each of the three agent prompts ends with the exact `shellRule` section for its own frontmatter, and a test fails when they drift.

## Read first (only these; use the line ranges)
- `internal/factory/backend.go` (`shellRule`, `splitFrontmatter`): the renderer from T1 and the front/body split
- `internal/factory/factory_test.go:380-388` (`TestBuilderPromptCodeHint`): reading the embedded agent file via `opencodeFS`
- `agents/factory-builder.md:1-22`, `agents/factory-verifier.md:1-20`, `agents/factory-overseer.md:1-28`: each frontmatter `permission.bash` list
- The last line of each of those three files (append after it)

## Do
1. Test first: in `internal/factory/factory_test.go`, after `TestShellRule`, add `TestAgentPromptsListAllowedCommands`. For each of `builder`, `verifier`, `overseer`: read `agents/factory-<name>.md` from `opencodeFS`, `front, body := splitFrontmatter(...)`, `want := shellRule(front)`; if `!strings.HasSuffix(body, "\n"+want)`, `t.Errorf("agents/factory-%s.md must end with the rendered shell rule:\n%s", name, want)`. Run `factory test internal/factory/factory_test.go`; it must fail and print the three wanted blocks.
2. Append each printed block to the end of its agent file, preceded by one blank line. Copy the block exactly (backticks, order, trailing newline). Use the Edit tool; derive the list from that file's frontmatter if the output is cut off (allowed patterns only, in file order, skipping `"*"` and deny entries; builder has no Edit-less variant, verifier has `edit: deny` so it gets "You can't edit files.").
3. Rerun the focused test until it passes.

## Verify
- Add test `TestAgentPromptsListAllowedCommands` in `internal/factory/factory_test.go`
- `factory test internal/factory/factory_test.go` must pass (it also covers `TestSplitFrontmatter` and `TestBuilderPromptCodeHint`, which must stay green), then the full gate

## Constraints
- Expected size: ~45 changed lines across 4 files. If it's much bigger, stop and report.
- Don't touch: the frontmatter of any agent file, the existing numbered steps, `shellRule`'s wording (change the md, not the renderer)

## Out of scope
- install.go, `agentCmdTemplate` (the claude prompt.md is the body, so it picks the section up unchanged)
