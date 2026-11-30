## Repro
1. In a repo whose tracked `.gitignore` contains `.factory/` (this repo does), run `factory init` (writes `.factory/*` and `!.factory/history/` to `.git/info/exclude`).
2. Merge any item with `factory run`.
3. `git ls-files .factory` on the factory branch.

## Expected
`.factory/history/...` is staged and committed in the squash commit.

## Actual
Nothing under `.factory/` is tracked. Each merge logs `warning: history not staged: ... ignored by one of your .gitignore files`. Git can't re-include files under a directory that a `.gitignore` excludes as a whole, so the `!.factory/history/` exclude rule has no effect.

## Suspected area
- `internal/factory/run.go:1077-1094` (`stageHistory`): plain `git add -- .factory/history`
- `internal/factory/cmd_pm.go:41-83` (`ensureExclude`, `cmdInit`): no check of the tracked `.gitignore`

## Acceptance criteria
- **AC1**: a regression test reproduces the bug and passes after the fix
- **AC2**: stageHistory stages `.factory/history` files even when the repo's `.gitignore` contains `.factory/`
- **AC3**: `factory init` prints a warning suggesting `.factory/*` plus `!.factory/history/` when the root `.gitignore` ignores `.factory/` as a whole directory, and prints nothing extra otherwise

## Out of scope
- Rewriting users' `.gitignore` files automatically
- Changing ensureExclude's rules
