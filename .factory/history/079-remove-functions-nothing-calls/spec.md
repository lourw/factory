## Problem
`deadcode -test ./...` (golang.org/x/tools/cmd/deadcode) reports functions that neither production code nor tests reach: leftovers from the store/gitx refactors and the removed gc command. They make the package look bigger than it is and mislead readers about what's live.
## Acceptance criteria
- **AC1**: None of these are defined any more: `cmdGC` (cmd_land.go), `Store.removeAgentSession` and `writeRegistry` (cmd_must.go), `itemLine` (cmd_pm.go), `gitPathExists` (git.go), `scanItem`, `scanner`, `itemCols` and `inClause` (internal/factory/store.go), `Store.Root` (internal/store/store.go); the gate passes
## Out of scope
- Exiting forms in cmd_must.go that only tests call (agentSessions, addRunningJob, runningJobs, needsYou, ...): tests use them deliberately
- `shellRule` (backend.go): only TestAgentPromptsListAllowedCommands calls it, by design
- `tui.Table.Render`, `store.Meta`, `store.GetDoc`: public package API with tests; the wrapper item will start calling Meta/GetDoc
- gitx.PathExists itself
## Assumptions
- Deleting writeRegistry keeps writeRegistryErr (still used by register paths)
