Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: extracted `cmdLand`'s body into new `landFactory(s *Store, logf func(string, ...any)) error` (doc comment above `cmdLand`). `die(...)` → `return fmt.Errorf(...)` with identical text; `fmt.Printf`/`fmt.Println` → `logf(...)` minus trailing newline; "already at factory" logs and returns nil; `syncTags(s, s.root, logf)`; post_land failure still only warns on stderr (land already happened); `defer teardownLand(s, tmp)` stayed inside. `cmdLand` is now a thin wrapper: active-run check, `landFactory` with a printf-style logf, `die("%v", err)` on error, unchanged `--push` block (`mb := mainBranch(s)` moved inside the push branch since it is only used there).
- `internal/factory/land_test.go`: new; helper `landRepo(t, withFactory bool) string` (git init -q -b main, user config, ensureExclude, commit a.txt; optional factory branch +b.txt then checkout main), copied from history_stage_test.go.
## Tests
- `TestLandFactoryFastForwards` in `internal/factory/land_test.go`: landFactory returns nil, `git rev-parse main` equals `git rev-parse factory`, and a logged line contains "commit(s) landed" (AC1).
- `TestLandFactoryNoFactoryBranch` in `internal/factory/land_test.go`: without a factory branch landFactory returns a non-nil error containing "no `factory` branch" and does not exit (AC2).
- Wrote tests first; they failed to build (`undefined: landFactory`), then passed after the refactor. `factory test internal/factory/land_test.go` PASS; `factory gate --item 51 --task 1` PASS.
## Follow-ups
- Accepted nuance from the packet: in the "already at factory" case `--push` now still runs (previously the early return skipped it); pushing an up-to-date main is a no-op.
- `mb := mainBranch(s)` in the `--push` block is a second call (landFactory computes its own locally); packet dictated the wrapper shape, so no shared variable. Harmless, cheap.
