## Problem
`factory --help` and `factory help <group>` print a uniform block of command lines that's hard to scan. On a terminal, command names should stand out from their synopsis and description. Agents and the skill read help through pipes, so plain output must not change.

## Acceptance criteria
- **AC1**: with `styled` true, usage() prints the `usage:` heading bold, each command name bold cyan, the synopsis (the usage text up to its first `: `) gray, the description in the default color, and the `more:` line gray; `tui.Strip` of the styled output equals the plain output
- **AC2**: with `styled` false, usage() output is byte-identical to today

## Out of scope
- Per-command `--help` lines
