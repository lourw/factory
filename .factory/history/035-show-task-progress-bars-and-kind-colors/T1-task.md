## Goal
Styled board rows show task progress as a colored bar and the kind in its own color. Plain output stays as it is.

## Read first (only these; use the line ranges)
- `internal/factory/ui.go:1-45`: `styled`, `st`, `statusStyles`/`stStatus` (the map+helper pattern to copy), `taskGlyphs`
- `internal/factory/cmd_human.go:232-248`: `renderBoardStyled`; line 247 builds the row with `progress(s.tasks(it))` and `kindScope(it)`
- `internal/factory/cmd_pm.go:31-36`: `kindScope` (format `kind(scope)`)
- `internal/factory/store.go:586-604`: `progress` (plain n/m). NOTE: it counts dropped tasks in m; taskBar must NOT (see Do)
- `internal/factory/ui_test.go:1-22`: `withStyled` helper; `internal/tui/width.go:12` `tui.Strip`; `internal/tui/style.go:9-15` colors

## Do
- In ui.go add `func taskBar(ts []Task) string`:
  - Skip tasks with Status "dropped". Let m = number left, n = number with Status "verified".
  - If m == 0 → return "-".
  - If m > 10 → return `fmt.Sprintf("%d/%d", n, m)` (no cells).
  - Otherwise, one cell per remaining task in order: verified → `st(tui.Green, "▰")`, built → `st(tui.Yellow, "▰")`, failed/blocked → `st(tui.Red, "▰")`, todo (and anything else) → `st(tui.Gray, "▱")`. Then append `fmt.Sprintf(" %d/%d", n, m)`.
- In ui.go add `kindStyles` map (feat Cyan, fix Red, perf Magenta, refactor Blue) and `func stKind(kind string) string`. Kinds not in the map use tui.Gray. Wrap the kind with `st`, so the result is plain text when not styled.
- In cmd_human.go renderBoardStyled (line 247): replace `progress(s.tasks(it))` with `taskBar(s.tasks(it))`, and replace `kindScope(it)` with `stKind(it.Kind)` plus `st(tui.Gray, "("+it.Scope+")")` when `it.Scope != ""`.
- Do not touch `progress`, `kindScope`, `boardLine` or any plain-path code.

## Verify
- Add `TestTaskBar` to `internal/factory/ui_test.go`, with `withStyled(t, true)`:
  - tasks [verified, built, todo] → `tui.Strip(got) == "▰▰▱ 1/3"`, and got contains "\x1b[32m▰" and "\x1b[33m▰"
  - [failed, blocked] → Strip == "▰▰ 0/2", contains "\x1b[31m▰"
  - [verified, dropped] → Strip == "▰ 1/1"
  - nil → "-"; [dropped] → "-"
  - 11 todo tasks → Strip == "0/11"
- Add `TestStKind`: with withStyled(t, false), stKind("feat") == "feat". With withStyled(t, true): stKind("feat") contains "\x1b[36m", "fix" contains "\x1b[31m", "perf" contains "\x1b[35m", "refactor" contains "\x1b[34m", and "docs" contains "\x1b[90m"
- `go test ./internal/factory/ -run 'TestTaskBar|TestStKind'` then `go test ./...`; `gofmt -l .` must print nothing

## Constraints
- About 50 changed lines across ui.go, ui_test.go and cmd_human.go. Stdlib only.
- Non-TTY board output must stay byte-for-byte the same (renderBoardStyled only runs when styled).

## Out of scope
- The plain board (`boardLine`), `factory show`, `progress`.
