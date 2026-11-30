## Problem
Apart from blocked tasks, `factory run` still parks items in about a dozen places: worktree or setup failure, a packet still stale after refresh, a refresh/planner/judge "park" decision, merge or squash failure, an integration task that didn't fix the gate. Each one leaves the item `parked`, and resuming it takes a manual `factory set --status ready`. Route each through the two mechanisms from items 043/044: a blocked task (the scheduler rescopes it) or `needsYou` (back to backlog with a note).

## Acceptance criteria
- **AC1**: no code path in `factory run` calls `Store.park` any more: refresh failures (still stale after refresh, or refresh says park) block the task so it gets rescoped; worktree/setup, planner, judge, merge, squash and integration-gate failures call `needsYou`
- **AC2**: the plan, refresh and judge briefs offer `needs-human` instead of `park` in their return block, the scheduler still accepts `park` from older agents, and the overseer agent's rules no longer tell it to park

## Out of scope
- Removing the `parked` status, `factory set --status parked`, `clean --parked`, and the docs (next item).

## Assumptions
- `needsYou` and `runner.block` exist (item 044).
