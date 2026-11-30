## Problem
The styled board (item 007) still shows progress as `1/3` and every kind(scope) in the same color, so you can't see at a glance how far each feature has got or what kind of work it is. On a terminal, progress should be a small bar and kinds should be color-coded.

## Acceptance criteria
- **AC1**: `taskBar(tasks)` returns one cell per non-dropped task: green `▰` for verified, yellow `▰` for built, red `▰` for failed/blocked, gray `▱` for todo, followed by ` n/m`; with more than 10 tasks it shows only `n/m`; with no tasks it returns `-`; `tui.Strip` of the result keeps the ` n/m` text
- **AC2**: `stKind(kind)` colors feat cyan, fix red, perf magenta, refactor blue, and every other kind gray (no-op when not styled); renderBoardStyled uses taskBar for the progress cell and stKind for the kind part of kind(scope)

## Out of scope
- The plain board; `factory show`
