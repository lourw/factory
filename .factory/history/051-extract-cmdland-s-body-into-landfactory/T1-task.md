## Goal
Split `cmdLand` into a thin CLI wrapper and `landFactory(s *Store, logf func(string, ...any)) error`, which does the actual landing and returns errors instead of calling `die`. No behaviour change for `factory land` (one accepted nuance below).

## Read first (only these; use the line ranges)
- `internal/factory/git.go:305-387`: `cmdLand` and `teardownLand`; this is all you change
- `internal/factory/history_stage_test.go:1-31`: how tests build a throwaway git repo (git init, user config, `ensureExclude`, commit); copy it

## Do
1. Directly above `cmdLand`, add a doc comment and `func landFactory(s *Store, logf func(string, ...any)) error`. Move into it every line of `cmdLand`'s body after the active-run check (from `mb := mainBranch(s)` up to and including the post_land hook block). Keep the lines in their current order so the diff stays small.
2. Inside `landFactory`:
   - Every `die(format, args...)` becomes `return fmt.Errorf(format, args...)` with the same message text.
   - Every `fmt.Printf("...\n", ...)` and `fmt.Println(summary)` becomes `logf(...)` with the same text minus the trailing newline (logf callers print one line per call).
   - The "already at factory" case logs its line and returns nil.
   - `syncTags(s, s.root, func(format string, a ...any) { fmt.Printf(format+"\n", a...) })` becomes `syncTags(s, s.root, logf)`.
   - The `post_land` failure warning stays `fmt.Fprintln(os.Stderr, warnLine(...))` and does not return an error (land already happened). Hook stdout/stderr stay `os.Stdout`/`os.Stderr`.
   - `defer teardownLand(s, tmp)` stays inside `landFactory`.
   - End with `return nil`.
3. `cmdLand` becomes:
   ```go
   func cmdLand(a Args) {
       s := cur()
       if pid := activeRun(s.root); pid != 0 {
           die("a factory run is active (pid %d); wait for it to finish", pid)
       }
       if err := landFactory(s, func(format string, a ...any) { fmt.Printf(format+"\n", a...) }); err != nil {
           die("%v", err)
       }
       // existing `if a.Bools["push"] { ... }` block, unchanged
   }
   ```
   Accepted nuance: in the "already at factory" case `--push` now still runs; pushing an up-to-date main is a no-op.

## Verify
- Create `internal/factory/land_test.go` with a small helper `landRepo(t, withFactory bool) string` (copy the git setup from history_stage_test.go, but `git init -q -b main`): commit a.txt on main; if withFactory, `git checkout -q -b factory`, commit b.txt, `git checkout -q main`. Then:
  - `TestLandFactoryFastForwards`: `s := openStore(landRepo(t, true), true)`; call `landFactory` with a logf appending `fmt.Sprintf(format, a...)` to a slice. Assert err == nil, `git rev-parse main` equals `git rev-parse factory`, and a logged line contains "commit(s) landed".
  - `TestLandFactoryNoFactoryBranch`: repo without the factory branch; assert the error is non-nil and contains "no `factory` branch".
- `factory test internal/factory/land_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~30 changed lines in git.go plus ~50 in the new test file. If it's much bigger, stop and report.
- Don't touch: run.go, main.go, any other command.

## Out of scope
- Landing while a run is active (separate item).
- Changing any message text or the active-run check.
