Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/jobs.go`: new file (314 lines) — `package factory` + own imports (fmt, strconv, strings); holds the `// ---- jobs` divider plus the 14 declarations moved verbatim from run.go: `refreshJob`, `planJob`, `decidedLines`, `groomJob`, `retroJob`, `buildJob`, `changedDuring`, `verifyJob`, `failRound`, `block`, `maxRescopes` (with doc comment), `rescopeJob`, `judgeJob`.
- `internal/factory/merge.go`: new file (198 lines) — `package factory` + own imports (fmt, strconv, strings); holds `syncFactory`, the `factoryConflictKey`/`factoryConflict`/`setFactoryConflict` block, `giveUpRebase`, `pauseMerges`, `mergeJob`, `stageHistory`, `itemUsage`, `mergeMessage`.
- `internal/factory/run.go`: 498 lines deleted, 0 inserted (pure move). Retains the runner type, entry, scheduling, `staleGate`/`markRefreshed`/`wasRefreshed`/`stopOnDie`/`agentDied`/`agentAnswered`, and everything from `recover` onward, unchanged. All imports still used, none dropped. No other file touched (agent.go untouched).
- Move procedure: exact text extracted via `sed -n` and written with Write; deletions performed with the Edit tool (the packet's `sed -i` is disallowed by my tool policy — same effect, and the Edit's unique exact-match success proves the moved text is byte-identical).
## Tests
- `factory test internal/factory/agent_split_test.go`: PASS — compiles the whole `internal/factory` package and runs the split-guard test; no test files edited.
- `factory gate --item 66 --task 2`: PASS on format, lint, test, build.
## Follow-ups
- `factory test internal/factory` (bare directory arg) resolves to `go test ./internal` and reports "setup failed"; pass a test file (or name pattern) instead. Worth noting in future packets' Verify lines.
- Recovery/summary/cmdRun/runner type remain in run.go for the next task, as scoped.
