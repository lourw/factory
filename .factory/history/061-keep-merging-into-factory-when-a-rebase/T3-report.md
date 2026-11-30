Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: `landFactory` now checks `s.factoryConflict()` right after the "no `factory` branch" check; while the note is set and main is not an ancestor of factory it returns `<note>; run `factory run` to retry the resolve or rebase factory onto <main> manually, then land` without attempting the rebase; when main is already an ancestor the stale note is cleared and landing proceeds.
- `internal/factory/land_test.go`: two new tests.
## Tests
- `TestLandFactoryRefusesOnConflictNote` in `internal/factory/land_test.go`: with a note set and main moved ahead of factory, landFactory errors containing the note and main's sha is unchanged.
- `TestLandFactoryClearsStaleConflictNote` in `internal/factory/land_test.go`: with the note set but main an ancestor of factory, landFactory returns nil and the note is cleared.
- Confirmed test-first: both tests failed before the implementation ("expected an error while the conflict note applies" / "conflict note ... not cleared") and pass after. `factory test internal/factory/land_test.go` PASS; full gate PASS.
## Follow-ups
- None. cmdLand and syncFactory untouched; resolving the conflict from `factory land` stays out of scope.
