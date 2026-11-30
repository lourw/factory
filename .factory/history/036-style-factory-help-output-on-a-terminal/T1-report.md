Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/main.go`: added `helpLine(name, usage string) string` — plain output equals the old `fmt.Sprintf("  %-10s %s", name, usage)`; styled pads the name to 10 visible columns then bold-cyans it and grays the synopsis up to the first ": " (whole usage gray when absent). `usage()` now prints its three heading strings and the `more:` line through `st` (Bold / Gray), trailing newlines kept outside the styling; command rows go through `helpLine`.
- `internal/factory/factory_test.go`: added `TestUsageStyledStripsToPlain` plus the `factory/internal/tui` import.
## Tests
- `TestUsageStyledStripsToPlain` in `internal/factory/factory_test.go`: proves styled usage("human") differs from plain, `tui.Strip(styled) == plain` (AC1), styled contains `\x1b[1;36m` (`Bold.Add(Cyan)` composes to "1;36" per style.go), and — via the existing whole-package suite and e2e scripts against non-TTY output — AC2 byte-identity. Written first and observed failing ("styled usage() output equals plain output") before implementing.
## Follow-ups
- `helpExtras` lines are left unstyled; the packet did not ask to style them.
- Only the "human" group is exercised by the test; "skill"/"agent"/"internal" headings use the same `st(tui.Bold, ...)` path, which is a no-op when unstyled.
