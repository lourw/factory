## Problem
`syncFactory` (internal/factory/run.go) rebases factory onto main before every merge. When the overseer can't resolve the rebase conflicts it aborts and pauses all merges for the rest of the run. But features are based on factory, not main, so merging into factory can safely continue; only landing needs factory on top of main. Today one main/factory conflict stalls the whole queue.

## Acceptance criteria
- **AC1**: after an unresolved rebase of factory onto main, the runner records the note "factory conflicts with main: <files>" (meta `factory_conflict`), does not pause merges, and skips further rebase attempts for the rest of the run; a later successful sync clears the note
- **AC2**: the run summary and the board header show the factory conflict note when it is set
- **AC3**: `landFactory` refuses with the conflict note while it is set and main is still not an ancestor of factory, and clears a note that no longer applies

## Out of scope
- The non-conflict rebase failure path (`rebase onto main failed`) keeps pausing merges.
- Resolving the conflict automatically in `factory land`.

## Assumptions
- Requires item 051 (landFactory) merged, for T3.
- "Retry once per run": each new `factory run` tries the rebase (and overseer resolve) once; after it gives up, syncFactory returns true without rebasing until the run ends.
