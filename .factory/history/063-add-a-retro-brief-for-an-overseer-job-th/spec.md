## Problem
Retro (refresh the code map and lessons after merges) only happens when a human runs the skill's "Retro mode"; `factory board` shows `map stale (33 merged since)`. To run it as an overseer job during `factory run` (next item), the overseer needs a self-contained brief like the other jobs: the retro digest, the current map and lessons, the skill's retro rules, and a return block.

## Acceptance criteria
- **AC1**: `factory brief retro` (no item argument) prints a brief containing the retro digest since the map was saved, the current code map, the project lessons, the retro rules (rewrite only changed map sections, map ≤120 lines, 1-3 lessons only for recurring friction) and the return block `DECISION: updated | unchanged`
- **AC2**: the overseer agent's job list and `factory brief` help name the `retro` job

## Out of scope
- Launching the job from `factory run` (next item).

## Assumptions
- Builds on item 044, which also edits the `cmdBrief` kind lists and the overseer's Jobs list.
