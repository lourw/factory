## Problem
Outside store.go, library files still exit the process: `mainBranch` dies when it can't determine the branch (git.go ~178-197), `ensureIntegration` dies or `check`s (~201-218), `acquireRunLock` dies when a run is active (~255-260), and stale.go, tags.go, history.go and history_project.go call the exiting Store wrappers. Some library files also host whole commands (`cmdLand`, `cmdGC` in git.go, `cmdInstall` in install.go, `cmdStale` in stale.go), whose `die` calls are legitimate but sit in the wrong layer. This slice converts the git and refs helpers to return errors and moves the commands into cmd_*.go files.

## Acceptance criteria
- **AC1**: `acquireRunLockErr` returns `a factory run is already active (pid N)` when the lock holds a live pid, and `ensureIntegrationErr` returns `the factory branch is checked out in <dir>; ...` when another worktree has the factory branch, both without exiting
- **AC2**: `cmdLand`, `cmdGC`, `cmdInstall` and `cmdStale` (with their command-only helpers) live in cmd_*.go files; `TestLibraryGitFilesDoNotExit` in `internal/factory/exit_test.go` runs `exitingCalls` on git.go, stale.go, install.go, tags.go, history.go and history_project.go and finds nothing

## Out of scope
- The runner (scheduler, jobs, merge, agent, recover): later items switch it to the Err forms.
- Changing what any command prints.

## Assumptions
- Requires the store.go slices merged (`exitingCalls` in exit_test.go, `cmd_must.go`, the Store `Err` forms) and the land-while-running item merged (it extracts `landFactory` from `cmdLand`). If `landFactory` already returns errors, it stays in git.go; if it still calls `die`/`check`, it moves to cmd_land.go with cmdLand.
- `gc` keeps its signature; an item-lookup error there counts as "keep" (never delete a worktree it can't classify).
