## Problem
The code map and lessons only get refreshed when a human runs a retro; `factory board` currently shows `map stale (33 merged since)`, so every planner and builder reads an outdated map. `factory brief retro` (item 063) gives the overseer a retro job; `factory run` should launch it by itself once enough items merged since the map was saved.

## Acceptance criteria
- **AC1**: `retroCandidate` is true only when the code map exists, at least `retro_after` items merged since it was saved (config, default 5; 0 disables), no retro ran yet this run, and a slot is free
- **AC2**: `factory run` launches the retro overseer job (`factory brief retro`, in the factory worktree) when `retroCandidate` is true; a `DECISION: unchanged` answer refreshes the map's timestamp so the map no longer counts as stale; `factory run --dry-run` prints `would run retro`

## Out of scope
- Changing the retro brief or the digest.
- Retro without an existing map (that's init's job).

## Assumptions
- The retro job uses item id 0 (`retroItem`, slug `retro`) in the runner's maps and in agent_runs; no real item has id 0.
- Retro sorts after builds and backlog planning (action prio 4).
