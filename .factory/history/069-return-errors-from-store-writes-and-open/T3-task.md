## Goal
Opening the store and writing the registry return errors; `cur`, `openStore`, `writeRegistry` and `register` exiting forms move to cmd_must.go; a test proves store.go no longer exits.

## Read first (only these; use the line ranges; refs are at tip b0c0a7c4ccf5)
- `internal/factory/store.go:140-152`: `openStore` (the schema `Exec` is gone; the schema is now migration step 1 run by `runMigrations`)
- `internal/factory/store.go:211-214`: `migrate` = `check(s.runMigrations(migrations))`; `runMigrations` (store.go:219-241) already returns `error`
- `internal/factory/store.go:243-264`: `hasColumn` already returns `(bool, error)` — no Err rename needed
- `internal/factory/store.go:321`: `cur`
- `internal/factory/store.go:744-750`: `needsYou` — calls `s.exec` and `s.setStatus`, which b0c0a7c moved to cmd_must.go, so the exit test flags it
- `internal/factory/store.go:865-879`: `writeRegistry`, `register`
- `internal/factory/cmd_must.go`: wrappers so far (die, check, git, exec, item, event, setStatus, taskN, task, items, itemsWithStatus, tasks, agentSessions, addRunningJob, runningJobs, mergedSince, plus the T1/T2 write wrappers)

## Do
1. `openStoreErr(root string, create bool) (*Store, error)`: missing db without create → `fmt.Errorf("no factory db in %s (run `factory init`)", root)`; return the MkdirAll/Open/migrate errors (close the db on error after Open). There is no longer an `Exec` in openStore to return.
2. `func (s *Store) migrate() error { return s.runMigrations(migrations) }`. Keep the name `migrate` (only openStore calls it; the two `s.migrate()` statements in factory_test.go still compile discarding the result). Do NOT add `hasColumnErr` — hasColumn already returns `(bool, error)`.
3. `writeRegistryErr(paths []string) error` and `registerErr(root string) error` in store.go; `registerErr` calls `registry()` and `writeRegistryErr`.
4. `needsYouErr(it Item, reason string) error` in store.go: `parkWorktree(s, it)`, then `s.execErr(...)` (return err), then `return s.setStatusErr(it, "backlog", "needs you: "+reason)`. Move the exiting `needsYou` to cmd_must.go as `func (s *Store) needsYou(it Item, reason string) { check(s.needsYouErr(it, reason)) }` — its call sites (jobs.go, scheduler.go, merge.go, integration.go, tests) are unchanged, following the refreshItemStatus pattern.
5. Move `cur()` to cmd_must.go; add exiting wrappers `openStore`, `writeRegistry`, `register` there with the old signatures.
6. Add `internal/factory/exit_test.go` with a reusable helper and the test:
   ```go
   // exitingCalls lists calls in file that can exit the process: die, check, os.Exit,
   // or any function or method declared in cmd_must.go.
   func exitingCalls(t *testing.T, file string) []string
   ```
   Use `go/parser.ParseFile` on `cmd_must.go` to collect `FuncDecl` names (methods included), then `ast.Inspect` the target file: a `CallExpr` whose `Fun` is an `*ast.Ident` named `die`/`check`/a wrapper, or a `*ast.SelectorExpr` whose `Sel.Name` is a wrapper name, or `os.Exit`, is reported as `file:line name`. `TestStoreGoDoesNotExit` calls it on `store.go` and fails listing the hits.
7. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestOpenStoreErrMissingDB` in `internal/factory/store_err_test.go` (exists; follow its style): `openStoreErr(t.TempDir(), false)` returns nil and an error containing `no factory db in`.
- Add `TestStoreGoDoesNotExit` in `internal/factory/exit_test.go` as above. The only exiting call sites in store.go are openStore (die + 2 check), migrate (check), needsYou (s.exec, s.setStatus) and writeRegistry (2 check) — all converted above; fix any other hit by switching it to the Err form.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~90 changed lines across store.go, cmd_must.go and the two tests.
- Don't touch: git.go (`mainBranch` and `parkWorktree` stay there; being declared in git.go is what keeps the test from flagging `nextFor` (store.go:580) and `needsYouErr`), and don't touch the call sites in cmd_pm.go, scheduler.go, jobs.go, merge.go, integration.go or the test files — they keep calling the exiting wrappers.
