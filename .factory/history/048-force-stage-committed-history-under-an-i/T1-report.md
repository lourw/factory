Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: `stageHistory` now stages with `git add -f -- .factory/history`; added a one-line comment explaining `-f` is needed because a repo `.gitignore` may ignore `.factory/` as a whole and an exclude rule can't re-include it.
- `internal/factory/history_stage_test.go`: added `TestStageHistoryUnderIgnoredFactoryDir` regression test.
## Tests
- `TestStageHistoryUnderIgnoredFactoryDir` in `internal/factory/history_stage_test.go`: temp repo with a tracked `.gitignore` containing `.factory/`; proves `stageHistory` stages `.factory/history/<fid>-<slug>/item.json` and `.factory/history/_project/gate.json`. Verified it fails before the fix (nothing staged) and passes after.
- `factory test internal/factory/history_stage_test.go`: both tests pass.
- `factory gate --item 48 --task 1`: PASS on all four checks.
## Follow-ups
- None. The init warning was out of scope (T2).
