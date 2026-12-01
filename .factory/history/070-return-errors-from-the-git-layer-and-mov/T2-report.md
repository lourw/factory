Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/exit_test.go`: added `TestLibraryGitFilesDoNotExit` (AC2's test) running `exitingCalls` over git.go, stale.go, install.go, history.go, history_project.go. tags.go is not in the repo, so per the review's own fix ("add the test with an existing-file list") it is not in the list; a `t.Fatalf` on a nonexistent file would make the AC-named test un-runnable.
- `internal/factory/git.go`: `landFactory` now error-only — `mainBranch` → `mainBranchErr`, all seven `git(...)` → `gitOut(...)` with wrapped errors, `check(os.MkdirAll(...))` → returned `fmt.Errorf`. Success-path output byte-identical.
- `internal/factory/stale.go`: T1 pattern applied — `refBase` → `refBaseErr`, `storeRefs` → `storeRefsErr`, `refs` → `refsErr` (query/scan errors returned), `checkTask` → `checkTaskErr`; all internal calls use the Err forms and propagate.
- `internal/factory/cmd_must.go`: added exiting wrappers `refBase`, `storeRefs`, `refs`, `checkTask` (check + old signatures) so command-layer callers (cmd_doc.go, cmd_stale.go, cmd_task.go, cmd_import.go, scheduler.go) compile unchanged.
- `internal/factory/history.go`: import loop uses `mainBranchErr` (returns the error); `historyWriteItem` uses `tasksErr`; the local `exec` closure that shadowed `Store.exec` (AST-flagged false positive) renamed to `txExec` — pure rename.
- `internal/factory/history_project.go`: `historyImportProject` uses `putDocErr`/`execErr`/`setCfgErr` and returns errors instead of proceeding silently (previously died via check).
## Tests
- `TestLibraryGitFilesDoNotExit` in `internal/factory/exit_test.go`: proves the five existing library git-layer files contain no die/check/os.Exit/cmd_must wrapper calls; fails on the pre-fix tree (27 hits), passes after.
- Full `internal/factory` package suite (run via `factory test internal/factory/exit_test.go`, which runs the whole package per the configured test_focused): PASS, no test edits.
## Follow-ups
- AC2 lists `tags.go`, which does not exist; the AC should drop it or name its eventual file when created.
- scheduler.go:322 and integration.go:46 still call the exiting wrappers (`checkTask`, `storeRefs`); propagating errors through the scheduler is later-task work (packet said don't touch runner files).
- The review's "3 hits" undercounted: `exitingCalls` also flags every cmd_must.go wrapper call (git, exec, tasks, putDoc, setCfg, event, mainBranch), hence the broader conversion above; the review's own fix note authorized making all flagged call sites return errors.
- `factory test internal/factory` (dir arg) still hits the known test_focused quirk (`./internal [setup failed]`); used the file form, which runs the whole package.
