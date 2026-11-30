## Problem
The skill tells planners to import dependent items without `--ready` and ready them by hand after their prerequisites merge, so planned work piles up in backlog. With item-level requirements, the skill should declare `requires:` in the import header and `--ready` every fully planned item.

## Acceptance criteria
- **AC1**: SKILL.md's import example header includes a `requires:` line, and the "Layer it" guidance says to declare prerequisites with `requires:` and `--ready` every fully planned item (`factory run` starts each one once its requirements merge); it no longer tells planners to leave items out of `--ready` because of prerequisites
- **AC2**: README documents `requires:` (import header and `factory set --requires`) and that `factory run` waits for requirements within the same run
## Out of scope
- Code changes (item-level requires already shipped in item 038)
## Assumptions
- Item 038 (requires support in import, set and run) is merged.
