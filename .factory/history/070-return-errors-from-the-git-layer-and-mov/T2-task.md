## Goal
Commands live in the command layer: `cmd_land.go` (cmdLand, teardownLand, cmdGC), `cmd_install.go` (cmdInstall, writeInstalled), `cmd_stale.go` (cmdStale, staleReport, staleCount, briefRefresh). Pure moves.

## Read first (only these; use the line ranges; all ranges are at 32667bce2aff)
- `internal/factory/git.go:306-436`: `// ---- land` section — `cmdLand` (402-431) and `teardownLand` (433-436) move; the four line builders `landedLine`/`pushedLine`/`divergedLine`/`upToDateLine` (308-324) and `landFactory` (326-400) stay.
- `internal/factory/git.go:521-525`: `cmdGC` (end of file)
- `internal/factory/install.go:39-46`: `writeInstalled` (no doc comment)
- `internal/factory/install.go:102-159`: `cmdInstall` (doc comment 102-104; end of file)
- `internal/factory/stale.go:245-309`: `staleCount` (doc 245, body 246-257), `staleReport` (doc 259, body 260-286), `cmdStale` (288-309, no doc comment)
- `internal/factory/stale.go:343-369`: `briefRefresh` (end of file)

## Do
1. Move code without retyping it: find each declaration with `grep -nE '^(func|var|const|// -{10,})' <file>`, copy its range (doc comment through the closing `}`) with `sed -n 'A,Bp' <file> >> <new file>`, delete it with `sed -i 'A,Bd' <file>` (bottom-most range first).
2. New files start with `package factory` and an import block; fix imports with `go build ./...` (add `undefined`, drop `imported and not used`), then `gofmt -w` (it also collapses blank lines the deletions leave behind).
3. Land section: `landFactory` (git.go:326-400) returns an error (no `die`), so it stays in git.go together with the four line builders (308-324). `teardownLand` still moves to cmd_land.go per the Goal — its only caller is now `landFactory`, not `cmdLand`; same-package calls compile unchanged.
4. In stale.go, leave `capLines` (311-317) and `relevantHunks` (320-341) in place — `capLines` is also called from integration.go; the moved cmd_stale.go code calls `relevantHunks` unchanged across files.

## Verify
- `factory test internal/factory` passes with no test edits, then the full gate.

## Constraints
- ~195 moved lines, 0 logic lines changed, 6 files.
- Don't touch: function bodies; runner files (`runner.go:210` calls `s.staleCount` — same package, no edit needed).
