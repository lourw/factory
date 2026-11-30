## Problem
`factory land` prints its steps (already up to date, rebasing, landed, pushed) as plain lines, so the outcome doesn't stand out. On a terminal, the success lines should be green, the rebase notice yellow, and the no-op line gray.

## Acceptance criteria
- **AC1**: with `styled` true, cmdLand prints `<main> → <sha> (N commit(s) landed)` and `pushed <main> to <remote>` green with the sha bold, `<main> has diverged; rebasing factory onto it in a temporary worktree` yellow, and `<main> is already at factory (<sha>)` gray; `tui.Strip` of each styled line equals the plain line
- **AC2**: with `styled` false, cmdLand output is byte-identical (styling only through st)
## Out of scope
- Gate summary output inside land; die messages (item 031)
