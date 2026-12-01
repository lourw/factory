## Goal
The item-state helpers in store.go propagate errors instead of exiting.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:670-728`: `refreshItemStatus`, `markRerun` (pure helper `allVerified` just above, ~650; `taskList` follows markRerun)
- `internal/factory/store.go:739-750`: `needsYou` — this replaced `park` (item 046 dropped `park`); out of scope here
- `internal/factory/store.go:808-814`: `normTaskList` (calls package-level `taskN`)
- already-converted Err forms to call: `itemErr` (392), `tasksErr` (633), `execErr` (323), `eventErr` (435), `setStatusErr` (528), `taskNErr` (612)
- `internal/factory/rerun_test.go:1-45`: existing markRerun test (must keep passing via the wrapper)
- `internal/factory/cmd_must.go:1-55`: wrapper pattern (`check(...)`), where old names move

## Do
1. `refreshItemStatusErr(itemID int) error`: `itemErr(strconv.Itoa(itemID))`, `tasksErr`, `setStatusErr`, returning the first error; `allVerified(ts)` takes `[]Task` so it stays as-is.
2. `markRerunErr(it Item, n int, why string) ([]int, error)`: use `tasksErr`, `execErr` (the two `UPDATE`s), `eventErr`, `setStatusErr`; return on the first error. Leave its git calls (`gitOut`, `featureWorktree`) as they are — `gitOut` already returns errors.
3. `parkErr`: NOT needed — `park` no longer exists at this tip (replaced by `needsYou`); do not convert or touch `needsYou`.
4. `normTaskListErr(s string) (string, error)` using `taskNErr` (the rest of the body is unchanged).
5. Wrappers with the old names and signatures in cmd_must.go — `refreshItemStatus`, `markRerun`, `normTaskList` — each calling the Err form and `check`ing, per the file's pattern; callers unchanged.
6. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestItemStateHelpersReturnErrors` in `internal/factory/store_err_test.go`: `s.refreshItemStatusErr(999)` error equals `no item '999'`; `normTaskListErr("T1,x")` error contains `bad task ref 'x'`; `normTaskListErr("1, t2")` returns `T1,T2`.
- `factory test internal/factory` (rerun_test.go unchanged), then the full gate.

## Constraints
- ~55 changed lines (one fewer conversion than originally planned: `park` is gone). Don't touch callers outside store.go; only the new wrappers go in cmd_must.go.
