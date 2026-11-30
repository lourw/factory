## Repro
1. Plan an item with T1 and T2; T2's packet has `- `internal/factory/run.go:260-292`: launch (...)`, written when `launch` sat at 260-292 (packet_refs stores that base_commit).
2. T1 is built and edits run.go above line 260 (or inside launch).
3. `factory brief build <id> T2`.

## Expected
The `## Code` section inlines the window remapped through the base_commit..HEAD diff (still showing `launch`), or the current definition of the named identifier, or says the ref moved.

## Actual
`codeSection` (internal/factory/inline.go) inlines the raw `path:A-B` range at the worktree HEAD. In job 042-build-t2 three windows were wrong (run.go:260-292 no longer showed `launch`); ~10 of 65 inlined refs missed their named symbol, costing turns.

## Suspected area
- `internal/factory/inline.go:89-138`: codeSection uses r.Start/r.End unchanged
- `internal/factory/stale.go:70-112`: remapRange / parseHunks already do the remap for `factory stale`
- `internal/factory/stale.go:132-153`: storeRefs / refs keep each ref's base_commit
- `internal/factory/budget.go:21-22`: claude Reading line says "read whole files if useful"

## Acceptance criteria
- **AC1**: a regression test reproduces the bug and passes after the fix (a ref written at a base commit, with lines inserted above it afterwards, is inlined at its shifted range)
- **AC2**: when a later edit overlaps a ref's range, or the window lacks the identifier named first in the ref's description, the Code section inlines that identifier's definition; if it can't be found and the range was edited, the ref is listed as `(not inlined: moved)`
- **AC3**: the claude budget Reading line tells agents to read windows and whole files only under ~200 lines

## Out of scope
- Changing packet text or packet_refs rows at brief time (factory stale still owns that)
- The verify brief's Diff section
