Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: `openStore` → `openStoreErr(root, create) (*Store, error)` — missing db without create returns `no factory db in <root> (run \`factory init\`)`; MkdirAll/Open/migrate errors returned, db closed on migrate failure (there was no schema `Exec` left to return). `migrate()` now returns `error` (name kept; `s.migrate()` statements in factory_test.go still compile discarding the result). `needsYou` → `needsYouErr` (`parkWorktree`, `execErr` with err returned, `return s.setStatusErr(...)`). `writeRegistry` → `writeRegistryErr`, `register` → `registerErr` (calls `registry()` + `writeRegistryErr`). Removed `cur()`. No exiting calls remain in store.go.
- `internal/factory/cmd_must.go`: added exiting wrappers at the end: `needsYou` (check), `openStore` (check, returns *Store), `cur` (moved verbatim, calls the wrapper `openStore`), `writeRegistry` (check), `register` (check). All call sites (cmd files, scheduler.go, jobs.go, merge.go, integration.go, tests) unchanged.
- `internal/factory/exit_test.go`: new file with reusable `exitingCalls(t, file) []string` — parses cmd_must.go with `go/parser` to collect all `FuncDecl` names (methods included), then `ast.Inspect`s the target file reporting `file:line name` for `CallExpr`s whose Fun is an `*ast.Ident` named die/check/a wrapper, a `*ast.SelectorExpr` whose `Sel.Name` is a wrapper name, or `os.Exit`.
- `internal/factory/store_err_test.go`: added `TestOpenStoreErrMissingDB`.
## Tests
- `TestOpenStoreErrMissingDB` in `store_err_test.go`: `openStoreErr(t.TempDir(), false)` returns nil store and an error containing `no factory db in`.
- `TestStoreGoDoesNotExit` in `exit_test.go`: store.go has zero calls to die/check/os.Exit/cmd_must.go declarations; passes.
- Saw both fail first (build failure on `openStoreErr`, then exit-test hits), then pass after the conversion.
- `factory test internal/factory` still hits the known harness quirk (internal/ has no Go files); used the test-file paths, same as 068 T2 and 069 T1/T2. Full gate (format, lint, test, build) PASS.
## Follow-ups
- No `hasColumnErr` added — hasColumn already returns `(bool, error)` (per packet).
- `needsYouErr` keeps `parkWorktree` before the checks (unchanged behavior: it can git-park even if the DB write then fails); the exiting `needsYou` wrapper preserves prior semantics exactly.
