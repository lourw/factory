## Repro
1. Run `factory run` on the claude backend (`--permission-mode dontAsk` with the allowlist from `.factory/agents/<agent>.settings.json`).
2. Grep `.factory/logs/jobs/` for "don't ask mode": 41 of ~150 job logs hit denials.

## Expected
Agents only call allowed commands, because their prompt says which ones are allowed and how to edit and test.

## Actual
Builders write files with `cat >> f <<EOF` or `python3 - <<EOF`, prefix commands with `cd <worktree>;`, and call `go test`/`gofmt`/`sed -i` directly. Each is denied, then redone with Edit, wasting turns. The agent prompts (agents/*.md bodies) never list the allowed commands; the allowlist lives only in the frontmatter `permission.bash` block, which the agent never sees.

## Suspected area
- `agents/factory-builder.md`, `agents/factory-verifier.md`, `agents/factory-overseer.md`: frontmatter `permission` block vs. body
- `internal/factory/backend.go:292-339` (`claudeAllowedTools`): derives the claude allowlist from that frontmatter; the body becomes `.factory/agents/<name>.prompt.md` (`agentCmdTemplate`, backend.go:15-57)

## Acceptance criteria
- **AC1**: a regression test reproduces the bug and passes after the fix
- **AC2**: `shellRule(front)` renders every allowed Bash pattern from a frontmatter `permission.bash` block and no denied one, plus the no-`cd`-prefix rule, the edit-only-with-Edit/Write rule (only when edit is allowed) and the tests-only-via-`factory test`/`factory gate` rule

## Out of scope
- Changing any agent's allowlist
- Rewriting other parts of the agent prompts
- Gate config

## Assumptions
- The rule lives as a section at the end of each agents/*.md body, so it reaches both backends: opencode reads the md (copied or symlinked by install), claude gets the body as prompt.md. A test keeps the section and the frontmatter in sync.
