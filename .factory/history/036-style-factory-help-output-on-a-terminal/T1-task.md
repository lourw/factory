## Goal
Help is scannable on a terminal and unchanged in pipes.

## Read first (only these; use the line ranges)
- `internal/factory/main.go:181-204`: usage()
- `internal/factory/ui.go` (st)

## Do
- Add `func helpLine(name, usage string) string` in main.go. Plain result must equal today's `fmt.Sprintf("  %-10s %s", name, usage)`. Styled: pad the name to 10 visible columns before styling (`fmt.Sprintf("%-10s", name)`, then `st(tui.Bold.Add(tui.Cyan), padded)`). Split usage at the first ": ": if found, `st(tui.Gray, synopsis+":") + " " + description`; otherwise the whole usage gray.
- usage(): print the heading strings through `st(tui.Bold, ...)` (keep the trailing newlines outside the styling), print commands via helpLine, and print the `more:` line through `st(tui.Gray, ...)`.

## Verify
- Add `TestUsageStyledStripsToPlain` in `internal/factory/factory_test.go`: plain := captureStdout(usage("human")) with styled false; styled := the same with withStyled(t, true). Assert plain != styled, `tui.Strip(styled) == plain`, and styled contains "\x1b[1;36m" (or Bold then Cyan, depending on how Style.Add composes codes; check style.go).
- `go test ./internal/factory/ -run TestUsageStyled`

## Constraints
- ~30 lines across 2 files.
