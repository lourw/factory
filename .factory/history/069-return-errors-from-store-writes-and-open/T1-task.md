## Goal
Simple write helpers in store.go return errors; exiting wrappers with the old names go to cmd_must.go.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:299-319`: `setCfg`, `setMeta`
- `internal/factory/store.go:447-463`: `recordAgentRun`, `addAgentSession`, `removeAgentSession`
- `internal/factory/store.go:500-526`: `removeRunningJob`, `clearRunningJobs`
- `internal/factory/store.go:778-782`: `putDoc`
- `internal/factory/cmd_must.go:29-47`: wrapper style (the `event` wrapper at 41-43 is the closest example); new wrappers go at the end of the file, after `mergedSince`

## Do
1. In store.go convert each to return `error` (using `s.execErr`, discarding the `sql.Result`) and rename with the `Err` suffix: `setMetaErr`, `setCfgErr` (its `DELETE` path and its `setMetaErr` call both return their error), `recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `removeRunningJobErr`, `clearRunningJobsErr`, `putDocErr`.
2. In cmd_must.go add exiting wrappers with the old names and signatures: `func (s *Store) setMeta(key, val string) { check(s.setMetaErr(key, val)) }` and so on.
3. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestStoreWritesReturnErrors` to the existing `internal/factory/store_err_test.go` (it already has `TestStoreLookupsReturnErrors` and `TestStoreListsReturnErrors`; follow the latter's closed-db style): `s := newTestStore(t)`, `s.db.Close()`, then each converted function returns a non-nil error.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~60 changed lines across store.go, cmd_must.go and the test.
- Don't touch: callers outside store.go. Every caller (cmd files and library files such as `agent.go`, `recover.go`, `runner.go`, `git.go`) keeps compiling against the old wrapper names — b0c0a7c did the same for its lookups/lists, so leaving library call-sites on the exiting forms is intentional here.
