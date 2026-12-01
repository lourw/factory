Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: `markRerun` → `markRerunErr(it, n, why) ([]int, error)` propagating `tasksErr`, both `UPDATE` `execErr`s, `eventErr` and `setStatusErr` (first error returned; git calls `gitOut`/`featureWorktree` untouched). `normTaskList` → `normTaskListErr(s) (string, error)` using `taskNErr`, rest of body unchanged. `refreshItemStatusErr` needed no change — T1 already converted it and its wrapper exists.
- `internal/factory/cmd_must.go`: added exiting wrappers with the old names/signatures at the end: `markRerun` (checks, returns `[]int`) and `normTaskList` (checks, returns `string`). Callers unchanged.
- `internal/factory/store_err_test.go`: added `TestItemStateHelpersReturnErrors`.
- `parkErr` not created: `park` no longer exists at this tip (replaced by `needsYou`, left untouched per packet).
## Tests
- `TestItemStateHelpersReturnErrors` in `internal/factory/store_err_test.go`: `refreshItemStatusErr(999)` returns exactly `no item '999'`; `normTaskListErr("T1,x")` returns error containing `bad task ref 'x'`; `normTaskListErr("1, t2")` returns `T1,T2` with nil error.
- `TestMarkRerun` in `internal/factory/rerun_test.go` (unchanged): still passes through the new exiting wrapper.
- `factory test internal/factory/store_err_test.go` PASS; `factory test internal/factory/rerun_test.go` PASS; full gate PASS (format, lint, test, build). Used test-file paths, same harness quirk as 068 T2 / 069 T1 (`internal/factory` dir form).
## Follow-ups
- `needsYou` (store.go) still calls the exiting `s.exec`/`s.setStatus`; out of scope here, a later task should convert it if store.go is to become fully error-returning.
