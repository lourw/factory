## Goal
A new standard-library-only package holding copies of the pure git helpers, exported, with tests. internal/factory is not changed yet.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:111-136`: `gitOut`, `findRoot`
- `internal/factory/git.go:27-35`: `worktreeTop`
- `internal/factory/git.go:108-178`: `branchExists`, `isAncestor`, `gitRun`, `treeKey`, `isClean`, `gitPathExists`, `rebaseInProgress`, `mergeInProgress`, `conflictedFiles`
- `internal/factory/git.go:295-315`: `worktreeOwners`, `removeWorktree`

## Do
1. Create `internal/gitx/gitx.go` with `// Package gitx runs git processes. It knows nothing about factory's store.` and `package gitx`.
2. Copy each function body verbatim (use `sed -n 'A,Bp'` from the source files, then edit the signature line only), exported with doc comments: `gitOut`→`Out`, `gitRun`→`Run`, `branchExists`→`BranchExists`, `isAncestor`→`IsAncestor`, `treeKey`→`TreeKey`, `isClean`→`IsClean`, `gitPathExists`→`PathExists`, `rebaseInProgress`→`RebaseInProgress`, `mergeInProgress`→`MergeInProgress`, `conflictedFiles`→`ConflictedFiles`, `worktreeOwners`→`WorktreeOwners`, `removeWorktree`→`RemoveWorktree`, `findRoot`→`FindRoot`, `worktreeTop`→`Top`. Inside the copies, call the exported names.
3. `gofmt -w internal/gitx`.

## Verify
- Add `internal/gitx/gitx_test.go`:
  - helper `newRepo(t)`: `t.TempDir()`, `git init -q -b main`, `git -c user.email=t@t -c user.name=t commit -q --allow-empty -m init` (run with `exec.Command`, `t.Fatal` on error).
  - `TestOutAndRun`: `Out(dir, "rev-parse", "--abbrev-ref", "HEAD")` is `main`; `Out(dir, "bogus")` errors with a message starting `git bogus:`; `Run(dir, "bogus")` returns ok false.
  - `TestBranchAndCleanState`: `BranchExists(dir, "main")` true, `"nope"` false; `IsClean(dir)` true, false after writing an untracked file; `ConflictedFiles(dir)` nil; `MergeInProgress(dir)` and `RebaseInProgress(dir)` false.
  - `TestGitxImportsOnlyStdlib`: `go/parser.ParseFile` each non-test `.go` file in the package dir with `parser.ImportsOnly`; fail on any import path containing a `.` in its first element or starting with `factory/`.
- `go test ./internal/gitx/`, then the full gate.

## Constraints
- ~110 copied lines plus a ~50-line test, 2 new files. Bodies must be verbatim copies apart from renamed calls.
- Don't touch: internal/factory (T2).
