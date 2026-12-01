## Goal
stale.go, history.go and history_project.go use the Store `Err` forms and return errors; a test keeps these files and git.go/install.go from exiting.

## Read first (only these; use the line ranges)
- `internal/factory/stale.go:133-153`: `storeRefs`, `refs`
- `internal/factory/stale.go:210-233`: `checkTask`
- `internal/factory/history.go:170-178`: `historyWriteItem` calls `s.tasks`
- `internal/factory/history_project.go:87-128`: import loop calls `s.getDoc`, `s.putDoc`, `s.exec`, `s.setCfg`
- `internal/factory/exit_test.go` (`exitingCalls`): from the store slice

## Do
1. stale.go: `storeRefsErr(itemID, n int, body string) error`, `refsErr(itemID, n int) ([]packetRef, error)`, `checkTaskErr(itemID, n int, fix bool) ([]refResult, error)` (uses `refsErr`, `putDocErr`, `execErr`, `eventErr`). Exiting wrappers `storeRefs`, `refs`, `checkTask` go to cmd_must.go.
2. history.go: `historyWriteItem` uses `tasksErr` and returns its error.
3. history_project.go: use `putDocErr`, `execErr`, `setCfgErr`; return `changed, err` on the first error.
4. Add `TestLibraryGitFilesDoNotExit` in `internal/factory/exit_test.go`: loop over `git.go stale.go install.go history.go history_project.go`, `exitingCalls(t, f)` must be empty. Fix any remaining hits (e.g. `check(os.MkdirAll(...))` in install.go helpers → return the error; the callers are commands, which `check` it).
5. `go build ./...`, `gofmt -w`.

Note: the former `tags.go` item (`tagCommit`, `syncTags`) is dropped: 6128b2e removed semver tagging and deleted the file, so it is out of the test loop and out of scope.

## Verify
- Add `TestLibraryGitFilesDoNotExit` as above.
- Add `TestCheckTaskErrClosedDB` in `internal/factory/store_err_test.go`: closed DB → `s.checkTaskErr(1, 1, false)` returns an error.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~80 changed lines. Don't touch: runner files, cmd_* callers (they use the wrappers).
