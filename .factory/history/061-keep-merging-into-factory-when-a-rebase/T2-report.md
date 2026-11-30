Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: `summary` now logs a yellow "needs you: <note>; rebase factory onto main (or let the next run retry) before `factory land`" line when `factoryConflict()` is set, after the `mergePaused` block and before the stopping block.
- `internal/factory/cmd_human.go`: added `conflict` to `boardHealth`'s string group; `boardHeader` sets `h.conflict = s.factoryConflict()` after `h.gate`; `plainHeader` appends `" | <note>"` to the first line (after the run segment); `styledHeader` appends the note in yellow after the run segment.
## Tests
- `TestHeaderShowsFactoryConflict` in `internal/factory/board_header_test.go`: proves plainHeader's first line ends with " | factory conflicts with main: a.go" and styledHeader contains the yellow-styled note; existing header tests pass unchanged.
- `TestSummaryShowsFactoryConflict` in `internal/factory/run_summary_test.go`: proves the captured summary contains "needs you: factory conflicts with main: a.go" when the note is set.
## Follow-ups
- `factory test <file1> <file2>` with two file args reports `FAIL internal/factory [setup failed]` even when all tests pass (package run shows `ok`); running each file alone or by test-name pattern passes. Harness quirk (go test file-list mode on package-internal test files), not introduced by this task — worth a separate fix so the packet's two-file verify command works.
- Confirmed test-first: both new tests failed before the implementation (unknown field `conflict`) and pass after.
