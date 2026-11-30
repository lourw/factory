## Goal
`stageHistory` must stage `.factory/history` even when a tracked `.gitignore` ignores `.factory/`. Use `git add -f`.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:1246-1263` (`stageHistory`): the `gitRun(fw, "add", "--", ".factory/history")` call to change
- `internal/factory/history_stage_test.go:1-52` (`TestStageHistory`): temp-repo test to copy

## Do
1. Test first: in `internal/factory/history_stage_test.go` add `TestStageHistoryUnderIgnoredFactoryDir`. Copy `TestStageHistory`'s setup (git init, user config, `ensureExclude(dir)`). Before the initial commit, also write `.gitignore` containing `.factory/\n` into `dir`, so `git add -A` commits it along with `a.txt`.
2. Then, same as the existing test: `newTestStore`, `newRunner(s, 1)`, `addItem`, `putDoc("spec", ...)`, `r.stageHistory(it, dir)`.
3. Assert that `git -C dir diff --cached --name-only` contains `.factory/history/<fid>-<slug>/item.json` and `.factory/history/_project/gate.json` (build the path the same way the existing test does).
4. Run `factory test internal/factory/history_stage_test.go`. The new test must FAIL (nothing staged).
5. Fix: in `stageHistory` (run.go ~1091), change the call to `gitRun(fw, "add", "-f", "--", ".factory/history")`. Add a one-line comment saying `-f` is needed because a repo `.gitignore` may ignore `.factory/` as a whole, and an exclude rule can't re-include it.
6. Rerun the focused test; both tests in the file must pass.

## Verify
- Add test `TestStageHistoryUnderIgnoredFactoryDir` in `internal/factory/history_stage_test.go`
- `factory test internal/factory/history_stage_test.go` must pass, then the full gate

## Constraints
- Expected size: ~35 changed lines across 2 files. If it's much bigger, stop and report.
- Don't touch: `ensureExclude`, `cmdInit`, `.gitignore` in the repo root

## Out of scope
- The init warning (T2)
