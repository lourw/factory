Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_pm.go`: added `factoryIgnoreWarning(root string) string` right after `ensureExclude` — reads `<root>/.gitignore` (returns "" on error), trims each line, and returns a warning naming `.factory/*` and `!.factory/history/` when a line is `.factory/`, `.factory`, `/.factory/` or `/.factory`; "" otherwise. `cmdInit` now prints it after `ensureExclude(root)` when non-empty.
- `internal/factory/exclude_test.go`: added `TestFactoryIgnoreWarning` table test (8 cases over `t.TempDir()`) plus `strPtr` helper and the `strings` import.
- `.gitignore`: replaced `.factory/` with `.factory/*` + `!.factory/history/`; kept `/factory` and `*.test`.
## Tests
- `TestFactoryIgnoreWarning` in `internal/factory/exclude_test.go`: proves no `.gitignore`, an unrelated rule, and the good `.factory/*` + `!.factory/history/` pattern produce no output, while each whole-directory ignore rule (bare, unslashed, anchored, and with a comment/leading+trailing spaces) produces a warning containing both `.factory/*` and `!.factory/history/`. Written first; failed to build (undefined func) before implementing, passes after.
- `factory test internal/factory/exclude_test.go`: PASS.
- `factory gate --item 48 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- Detection is exact-line matching per the packet; nested `.gitignore` files and `git check-ignore`-based detection stay out of scope.
- The warning prints only on `factory init`; repos that fix `.gitignore` later get no re-check (not requested).
