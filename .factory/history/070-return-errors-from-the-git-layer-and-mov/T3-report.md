Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store_err_test.go`: added `TestCheckTaskErrClosedDB` (closed DB → `s.checkTaskErr(1, 1, false)` returns an error).
- No source changes were needed: the packet's Do items were already landed by T2 (101aa41e) — stale.go has `storeRefsErr`/`refsErr`/`checkTaskErr` with exiting wrappers `storeRefs`/`refs`/`checkTask` in cmd_must.go; history.go's `historyWriteItem` uses `tasksErr`; history_project.go uses `putDocErr`/`execErr`/`setCfgErr` and returns `changed, err`; `TestLibraryGitFilesDoNotExit` exists in exit_test.go and passes over git.go, stale.go, install.go, history.go, history_project.go (install.go has no `check(os.MkdirAll(...))` hit).
## Tests
- `TestCheckTaskErrClosedDB` in `internal/factory/store_err_test.go`: proves `checkTaskErr` propagates a query error instead of exiting.
- `TestLibraryGitFilesDoNotExit` in `internal/factory/exit_test.go`: AC2's guard — no die/check/os.Exit/cmd_must calls in the six library files.
- `factory test internal/factory/store_err_test.go` (whole package): PASS. `factory gate --item 70 --task 3`: PASS on all four checks.
## Follow-ups
- AC2's file list mentions tags.go, but the file was deleted by 6128b2e (semver tagging removed); per the packet note it stays out of the test loop.
- AC2's command placement verified as-is: `cmdInstall` in cmd_install.go, `cmdStale` in cmd_stale.go, `cmdLand` and `cmdGC` in cmd_land.go.
- Note (not a defect): the brief's `factory test internal/factory` form fails with `./internal [setup failed]` because the configured test_focused is `go test ./$(dirname {})`; the file-path form runs the whole package (known harness quirk, recorded in items 049/056/059/069 history).
