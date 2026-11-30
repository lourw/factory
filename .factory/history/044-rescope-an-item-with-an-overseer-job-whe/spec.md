## Problem
When a task is still failing after 2 fix rounds, or the builder reports `blocked`/`failed`, `factory run` parks the item and waits for a human. Usually the task was scoped too large or the code needed a refactor first. A dedicated overseer job should rescope the remaining work automatically. The scheduler calls it directly when retries run out (no agent decides whether to rescope), and it is separate from the plan/groom/judge jobs.

## Acceptance criteria
- **AC1**: `factory brief rescope <item>` prints a rescope brief: the ACs, every task with status, fix rounds and note, the blocked task's packet and last verify findings, the branch diffstat, the commands to split/add/drop tasks, and the return block `DECISION: rescoped | needs-human`
- **AC2**: when a feature has a blocked task and nothing else is runnable, `nextAction` returns a `rescope` job instead of parking, as long as the item has been rescoped fewer than 2 times; the builder's blocked/failed path and the fix-rounds-exhausted path mark the task blocked without parking
- **AC3**: after 2 rescopes, or when the rescope job returns needs-human or leaves a task blocked, the item moves to `backlog` with a `needs you: <reason>` note: its slot is freed, its branch and worktree are kept, and `factory board` and backlog planning treat it like a planner "needs you" item

## Out of scope
- Removing the `parked` status and the other park call sites (worktree/setup/merge/refresh/judge); that's a follow-up item.
- Changing the plan, groom or judge briefs.

## Assumptions
- Rescope limit is a constant (`maxRescopes = 2`), counted in a new `items.rescopes` column.
- The overseer runs the rescope job in the feature worktree, using the same agent definition (`factory-overseer`) with a new brief kind.
