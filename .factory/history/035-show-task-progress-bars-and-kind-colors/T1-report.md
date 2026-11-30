Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/ui.go`: added `taskBar(ts []Task)` (colored `▰`/`▱` cells + ` n/m`, skips dropped, `-` when none, counts-only past 10), `kindStyles` map and `stKind(kind)` (feat cyan, fix red, perf magenta, refactor blue, others gray; plain when not styled); added `fmt` import.
- `internal/factory/cmd_human.go`: `renderBoardStyled` row now uses `taskBar(s.tasks(it))` for progress and `stKind(it.Kind)` + gray `(scope)` instead of `kindScope(it)`.
- `internal/factory/ui_test.go`: added `TestTaskBar` and `TestStKind`.

## Tests
- `TestTaskBar` in `internal/factory/ui_test.go`: proves bar cells/colors, dropped exclusion, `-` for empty/all-dropped, 11-task counts-only fallback, and `tui.Strip` keeping ` n/m`.
- `TestStKind` in `internal/factory/ui_test.go`: proves plain pass-through and per-kind colors incl. gray fallback.
- Focused run (`factory test internal/factory/ui_test.go`) failed before the implementation (undefined taskBar/stKind), passes after.

## Follow-ups
- None; plain path (`progress`, `kindScope`, `boardLine`) untouched, so non-TTY output is byte-for-byte unchanged.
