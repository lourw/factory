## Problem
With item-level requirements, a ready item can sit unstarted because its requirements haven't merged. Nothing currently says so: the board's next step still says `factory run`, and the run summary doesn't mention it. Users need to see what each item is waiting on, and whether that requirement is stuck (parked or dropped).

## Acceptance criteria
- **AC1**: `nextFor` for a ready item with unmet requirements returns `waits on 004, 006 (starts automatically once they merge)`, or `blocked: requires parked 004` when any unmet requirement is parked or dropped
- **AC2**: `factory show` prints a `requires: 004 merged, 006 ready` line (each id with its status) when the item has requirements
- **AC3**: the run summary prints `waiting (N):` followed by one `  NNN <title>: waits on …` line per ready item with unmet requirements, before the `remaining:` line

## Out of scope
- Styling (the styled board items render nextFor through their own code)
