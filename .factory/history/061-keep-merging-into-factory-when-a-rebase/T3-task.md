## Goal
`factory land` (and a land served by the runner) refuses with the conflict note while it still applies, instead of attempting a rebase that is known to conflict.

## Read first (only these; use the line ranges)
- `internal/factory/git.go` (`landFactory`): from item 051; the check goes right after the "no `factory` branch" check
- `internal/factory/run.go` (`factoryConflict`, `setFactoryConflict`): Store helpers from T1
- `internal/factory/git.go:110-116`: `isAncestor(dir, a, b)`
- `internal/factory/land_test.go`: `landRepo` helper and tests from item 051

## Do
1. In `landFactory`, after the `branchExists(... integrationBranch)` check:
   ```go
   if note := s.factoryConflict(); note != "" {
       if !isAncestor(s.root, mb, integrationBranch) {
           return fmt.Errorf("%s; run `factory run` to retry the resolve or rebase factory onto %s manually, then land", note, mb)
       }
       s.setFactoryConflict("")
   }
   ```
   (`mb` is already computed at the top of landFactory.)

## Verify
- Add `TestLandFactoryRefusesOnConflictNote` in `internal/factory/land_test.go`: repo from `landRepo(t, true)`, then add a commit on main (`git commit --allow-empty -qm m` on main) so main is no longer an ancestor of factory; `s.setFactoryConflict("factory conflicts with main: a.txt")`; landFactory returns an error containing "factory conflicts with main: a.txt", and main's sha is unchanged.
- Add `TestLandFactoryClearsStaleConflictNote`: `landRepo(t, true)` (main is an ancestor of factory); set the note; landFactory returns nil and `s.factoryConflict() == ""`.
- `factory test internal/factory/land_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~8 source lines, ~30 test lines.
- Don't touch: cmdLand, syncFactory.

## Out of scope
- Resolving the conflict from `factory land`.
