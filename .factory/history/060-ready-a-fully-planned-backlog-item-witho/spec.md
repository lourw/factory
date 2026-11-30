## Problem
Every backlog item goes through a groom job (an overseer agent run) before it's ready. In the last batch 19/19 groom jobs returned ready ($3.45), and 15 of them only turned an Assumptions line "Requires item NNN merged" into `requires` (e.g. `.factory/logs/jobs/*-008-plan-backlog.log`). When the plan is already complete, the scheduler can do that mechanically and skip the agent.

## Acceptance criteria
- **AC1**: `specRequires` turns spec lines like `- Requires item 006 (ui.go helpers) merged.` or `- Requires items 040 and 041 merged` into item ids and returns the spec without those lines
- **AC2**: during `factory run`, a backlog item with no planner note whose spec has ACs, whose todo tasks all have packets, with `staleCount == 0` and no `readyProblems` becomes ready without a groom job (status event `ready (readied without planning)`), after its "Requires item" lines moved into `requires`; any other backlog item is groomed as today
- **AC3**: `factory run --dry-run` prints `would ready (no planning)` for such an item and changes nothing

## Out of scope
- Changing the groom job or its brief.
- Readying items when `plan_backlog` is `off`.

## Assumptions
- Readying needs no free slot (no agent runs); the item still waits for a slot and its requires to start.
- An invalid id in a "Requires item" line (no such item) leaves the spec and requires untouched; the item then goes to groom.
