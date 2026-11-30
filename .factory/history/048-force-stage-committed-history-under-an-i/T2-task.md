## Goal
`factory init` warns when the repo's root `.gitignore` hides `.factory/` as a whole directory, because committed history can't be re-included. It suggests `.factory/*` plus `!.factory/history/`. Also fix this repo's own `.gitignore` the same way.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_pm.go:42-84` (`ensureExclude`, `cmdInit`): where the warning goes
- `internal/factory/exclude_test.go:1-40` (`TestEnsureExclude`): test style to copy
- `.gitignore` (3 lines)

## Do
1. Test first: in `internal/factory/exclude_test.go` add `TestFactoryIgnoreWarning`, a table test of a new function `factoryIgnoreWarning(root string) string` over a `t.TempDir()`. Each case writes `<dir>/.gitignore` (or writes none):
   - no `.gitignore` → `""`
   - `"node_modules/\n"` → `""`
   - `".factory/*\n!.factory/history/\n"` → `""`
   - each of `".factory/\n"`, `".factory\n"`, `"/.factory/\n"`, `"/.factory\n"`, and `"# x\n  .factory/  \n"` → non-empty, and it contains both `.factory/*` and `!.factory/history/`
2. Add `factoryIgnoreWarning` in `cmd_pm.go`, right after `ensureExclude`. Read `filepath.Join(root, ".gitignore")` (return "" on error). Trim each line; if it equals `.factory/`, `.factory`, `/.factory/` or `/.factory`, return a message along the lines of:
   `warning: .gitignore ignores .factory/ as a whole, so committed history (.factory/history/) can't be staged; replace that line with ".factory/*" and "!.factory/history/"`
   Otherwise return "".
3. In `cmdInit`, after `ensureExclude(root)`, add `if w := factoryIgnoreWarning(root); w != "" { fmt.Println(w) }`.
4. In the repo-root `.gitignore`, replace the `.factory/` line with two lines: `.factory/*` and `!.factory/history/`. Keep `/factory` and `*.test`.
5. `factory test internal/factory/exclude_test.go` must pass.

## Verify
- Add test `TestFactoryIgnoreWarning` in `internal/factory/exclude_test.go`
- `factory test internal/factory/exclude_test.go` must pass, then the full gate

## Constraints
- Expected size: ~50 changed lines across 3 files. If it's much bigger, stop and report.
- Don't touch: `ensureExclude`'s behaviour, `stageHistory`

## Out of scope
- Editing users' `.gitignore` from code; nested `.gitignore` files; `git check-ignore`-based detection
