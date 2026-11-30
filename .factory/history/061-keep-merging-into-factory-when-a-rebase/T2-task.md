## Goal
Make the recorded note visible: a yellow "needs you" line in the run summary and a segment on the board header's first line.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:1535-1613` (`summary`): add after the `mergePaused` block at 1605-1607, before the `if r.stopping.Load()` block at 1608
- `internal/factory/run.go:1329-1339`: `factoryConflict`/`setFactoryConflict` Store getter+setter from T1
- `internal/factory/cmd_human.go:97-184`: `boardHealth` (99-102), `boardHeader` (104-128), `plainHeader` (131-145), `styledHeader` (148-184)
- `internal/factory/board_header_test.go:1-60`: header test style (`TestPlainHeader`, `withStyled`)
- `internal/factory/run_summary_test.go:1-51`: summary test style (`TestSummaryStyled`: `newRunner(newTestStore(t), 1)`, temp log file, `captureStdout`)

## Do
1. In `summary`, after the `mergePaused` block (run.go:1605-1607): `if n := r.s.factoryConflict(); n != "" { r.log("%s", st(tui.Yellow, "needs you: "+n+"; rebase factory onto main (or let the next run retry) before `factory land`")) }`.
2. Add `conflict` to the `string` field group in `boardHealth` (cmd_human.go:100). In `boardHeader` set `h.conflict = s.factoryConflict()` with the other field assignments (e.g. after `h.gate = lastGate(s)`, line 120).
3. `plainHeader`: after the run segment (cmd_human.go:134-136), still before the `b.WriteString("\n")` on line 137, `if h.conflict != "" { b.WriteString(" | " + h.conflict) }`.
4. `styledHeader`: after the run segment (cmd_human.go:151-153), still before the `b.WriteString("\n")` on line 154, `if h.conflict != "" { b.WriteString("  " + st(tui.Yellow, h.conflict)) }`.

## Verify
- Add `TestHeaderShowsFactoryConflict` in `internal/factory/board_header_test.go`: a `boardHealth` with `conflict: "factory conflicts with main: a.go"`; plainHeader's first line ends with " | factory conflicts with main: a.go"; with `withStyled(t, true)`, styledHeader contains `tui.Yellow.S(h.conflict)`. Existing header tests must still pass unchanged.
- Add `TestSummaryShowsFactoryConflict` in `internal/factory/run_summary_test.go`: runner with a temp log file (copy TestSummaryStyled's setup at lines 12-20), `r.s.setFactoryConflict("factory conflicts with main: a.go")`; captured summary output contains "needs you: factory conflicts with main: a.go".
- `factory test internal/factory/board_header_test.go internal/factory/run_summary_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~15 changed lines in source, ~30 test lines.
- Don't touch: syncFactory, the board item list.

## Out of scope
- Land refusal (T3).
