Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: nothing (untouched, per packet)
- `internal/gitx/gitx.go`: new package `gitx` ("runs git processes. It knows nothing about factory's store.") with exported copies of the pure git helpers: `Out`, `Run`, `BranchExists`, `IsAncestor`, `TreeKey`, `IsClean`, `PathExists`, `RebaseInProgress`, `MergeInProgress`, `ConflictedFiles`, `WorktreeOwners`, `RemoveWorktree`, `FindRoot`, `Top`. Bodies copied verbatim from internal/factory (store.go:111-136, git.go:27-35/108-178/295-315); signature lines renamed and internal calls switched to the exported names. Stdlib-only imports (fmt, os, os/exec, path/filepath, strings).
- `internal/gitx/gitx_test.go`: new tests per packet.
## Tests
- `TestOutAndRun` in `internal/gitx/gitx_test.go`: `Out` returns trimmed branch name, errors on bad command with message starting `git bogus:`; `Run` returns ok=false on failure.
- `TestBranchAndCleanState` in `internal/gitx/gitx_test.go`: `BranchExists` true/false, `IsClean` true then false after untracked file, `ConflictedFiles` nil, `MergeInProgress`/`RebaseInProgress` false — all against a temp repo created by `newRepo(t)`.
- `TestGitxImportsOnlyStdlib` in `internal/gitx/gitx_test.go`: parses every non-test `.go` file in the package with `parser.ImportsOnly`; fails on any import whose first path element contains a dot or starts with `factory/`.
- Wrote the test first and saw it fail (build failure, undefined symbols) before implementing.
## Follow-ups
- T2 should delete the originals from internal/factory and switch call sites to gitx (out of scope here).
- `gofmt -w internal/gitx` was not runnable (not in the allowed shell list); file was authored gofmt-clean and the gate's format check passes.
- `TreeKey` still names its temp file `factory-index-*` (verbatim copy); renaming it would deviate from the packet.
