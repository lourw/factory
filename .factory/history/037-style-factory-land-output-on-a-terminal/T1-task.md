## Goal
Make the land outcome obvious at a glance on a terminal: the four land status lines are colored through st, while plain (non-TTY) output stays byte-identical to today.

## Read first (only these; use the line ranges)
- `internal/factory/git.go:309-366` (`landFactory`): three of the four lines to style — 328 `<mb> is already at factory (<sha8>)`, 335 `<mb> has diverged; rebasing factory onto it in a temporary worktree`, 366 `<mb> → <sha8> (<n> commit(s) landed)`. Each is a `logf(...)` call.
- `internal/factory/git.go:382-411` (`cmdLand`): the fourth line — 409 `fmt.Printf("pushed %s to %s\n", mb, remote)`.
- `internal/factory/ui.go:12-21` (`st`): `st(style, text)` returns text unchanged when `styled` is false. Color combos use `.Add` — see `st(statusStyles[status].Add(tui.Bold), status)` at `internal/factory/cmd_human.go:280`.
- `internal/factory/review_test.go:14-30`: test pattern (plain vs `withStyled(t, true)` + `tui.Strip`); `withStyled` is at `internal/factory/ui_test.go:17`.
- `internal/factory/land_test.go:45-67`: existing land test; add your test to this file.

## Do
- In `internal/factory/git.go` (the land section, above `landFactory`) add four small builders, each returning today's exact text styled per AC1; add the `factory/internal/tui` import to git.go (it is not imported yet):
  - `landedLine(mb, sha, n string) string` — whole line green, sha additionally bold: `st(tui.Green, mb+" → ") + st(tui.Green.Add(tui.Bold), sha) + st(tui.Green, " ("+n+" commit(s) landed)")`
  - `pushedLine(mb, remote string) string` — green `pushed <mb> to <remote>`
  - `divergedLine(mb string) string` — yellow `<mb> has diverged; rebasing factory onto it in a temporary worktree`
  - `upToDateLine(mb, sha string) string` — gray `<mb> is already at factory (<sha>)`
- Replace the call sites: 328 → `logf("%s", upToDateLine(mb, f[:8]))`, 335 → `logf("%s", divergedLine(mb))`, 366 → `logf("%s", landedLine(mb, f[:8], n))`, 409 → `fmt.Println(pushedLine(mb, remote))`.

## Verify
- Add `TestLandLines` in `internal/factory/land_test.go`: with `withStyled(t, false)` each builder returns today's exact plain string (e.g. `landedLine("main", "abcd1234", "2") == "main → abcd1234 (2 commit(s) landed)"`); with `withStyled(t, true)` each result contains `"\x1b["` and `tui.Strip(got)` equals that plain string.
- `go test ./internal/factory -run 'TestLand'` passes (the existing land tests assert `Contains("commit(s) landed")` and run with styled=false).
- `gofmt -l .` empty; e2e integrate scripts pass unchanged (non-TTY output is byte-identical).

## Constraints
- ~35 changed lines across 2 files (git.go, land_test.go). Much bigger → stop and report.
- The plain text of every line stays byte-for-byte what it is today (project lesson: plain stdout is parsed).
- Don't touch run.go logging: `r.log` already strips styling for the log file (`tui.Strip` at run.go:145), so styling the shared landFactory lines is safe for `factory run`.

## Out of scope
- The gate summary `logf` line (git.go:350) — leave plain.
- cmdLand's `a factory run is active…` (git.go:386) and `the run ended; landing directly` (390) lines.
- die/error message styling (item 031).
