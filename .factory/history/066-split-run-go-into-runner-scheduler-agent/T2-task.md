## Goal
Create `internal/factory/jobs.go` (overseer/builder/verifier/judge jobs) and `internal/factory/merge.go` (rebase, merge and squash), moved verbatim from run.go.

## Read first (only these; use the line ranges, from factory tip 7e0c6bc)
- `internal/factory/run.go:699-710`: `refreshJob`
- `internal/factory/run.go:1034-1326`: the `// ---- jobs` divider, `planJob`, `decidedLines`, `groomJob`, `retroJob`, `buildJob`, `changedDuring`, `verifyJob`, `failRound`, `block` (was `blockAndPark`), `maxRescopes` const, `rescopeJob`, `judgeJob`
- `internal/factory/run.go:1328-1517`: `syncFactory`, `factoryConflictKey` + `factoryConflict` + `setFactoryConflict`, `giveUpRebase`, `pauseMerges`, `mergeJob`, `stageHistory`, `itemUsage`, `mergeMessage`

## Do
Use the same move procedure as the agent.go move (do NOT retype code):
1. `grep -nE '^(func|type|var|const|// -{10,})' internal/factory/run.go`; a declaration runs from its doc comment to the first following line that is exactly `}` (single-line decls end on their line).
2. Create `internal/factory/jobs.go` (`package factory` + import block). Append, in order: the `// ---- jobs` divider (run.go:1034), `refreshJob`, `planJob`, `decidedLines`, `groomJob`, `retroJob`, `buildJob`, `changedDuring`, `verifyJob`, `failRound`, `block`, `maxRescopes` (const with its doc comment), `rescopeJob`, `judgeJob`.
3. Create `internal/factory/merge.go` (`package factory` + import block). Append, in order: `syncFactory`, the `factoryConflictKey`/`factoryConflict`/`setFactoryConflict` block (run.go:1373-1383, contiguous), `giveUpRebase`, `pauseMerges`, `mergeJob`, `stageHistory`, `itemUsage`, `mergeMessage`. There is no `syncTags` any more (semver tagging was removed); do not look for it.
4. Delete each moved range from run.go with `sed -i 'A,Bd'`, bottom-most first, re-running the grep before each delete. Delete the `// ---- jobs` divider line too.
5. `go build ./...`: add `undefined` packages to the new files' imports, drop `imported and not used` ones from run.go. `gofmt -w` the three files.

Stay in run.go (do not move): `staleGate`, `markRefreshed`, `wasRefreshed`, `stopOnDie`, `agentDied`, `agentAnswered`, the `runner` type and its fields (incl. `rebaseGaveUp`), everything from `recover` onward. Their callers in moved code compile unchanged (same package).

## Verify
- `go build ./... && go vet ./internal/factory/` clean.
- `factory test internal/factory` passes with no test edits, then the full gate.

## Constraints
- ~475 moved lines, 0 logic lines changed, 3 files. jobs.go and merge.go must each stay under 400 lines (~315 and ~200 with the split above); if jobs.go would exceed that, move the merge-adjacent pieces to merge.go instead.
- Don't touch: agent.go, any other file.

## Out of scope
- Recovery, summary, cmdRun, the runner type (next task).

## Assumptions
- DECIDED: `markRefreshed`/`wasRefreshed` stay in run.go — runner-state helpers, `wasRefreshed` is called by `staleGate` which stays.
- DECIDED: `decidedLines` moves with `groomJob` (its only caller); `maxRescopes` moves with `rescopeJob` (run.go's `nextAction` still sees it, same package); the factory-conflict helpers and `giveUpRebase` move with `syncFactory` (its only callers; `summary` uses the `factoryConflict()` getter, same package).
