Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: added `factory/internal/tui` import; added four line builders above `landFactory` — `landedLine` (green, sha bold via `tui.Green.Add(tui.Bold)`), `pushedLine` (green), `divergedLine` (yellow), `upToDateLine` (gray); replaced the three `landFactory` `logf` call sites and the `cmdLand` push `fmt.Printf` with them.
- `internal/factory/land_test.go`: added `TestLandLines` and the `tui` import.
## Tests
- `TestLandLines` in `internal/factory/land_test.go`: with `styled` false each builder returns today's exact plain string; with `styled` true each contains `\x1b[` and `tui.Strip` equals the plain string.
- `factory test internal/factory/land_test.go` passes (existing land tests assert `Contains("commit(s) landed")` with styled=false).
## Follow-ups
- None; gate summary line, run-active lines and die/error styling left untouched per packet scope.
