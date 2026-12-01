## Goal
internal/factory keeps its helper names (no call-site churn) but each becomes a one-line call into gitx.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:111-136`: `gitOut`, `findRoot`
- `internal/factory/git.go:27-35`, `internal/factory/git.go:108-178`, `internal/factory/git.go:295-315`: helpers to replace
- `internal/gitx/gitx.go`: the exported names from T1

## Do
1. Replace each helper body with a delegation, keeping the signature, e.g. `func gitRun(dir string, args ...string) (string, bool) { return gitx.Run(dir, args...) }`, `func findRoot() string { return gitx.FindRoot() }`, `func worktreeTop() string { return gitx.Top() }`. Keep the doc comments short (`// gitRun: see gitx.Run.`).
2. Add `"factory/internal/gitx"` to the imports of git.go and store.go; drop imports that became unused (`os/exec`, maybe `syscall`/`crypto` stay if still used elsewhere in the file: let `go build` tell you).
3. Add `TestFactoryGitHelpersDelegate` in new `internal/factory/layering_test.go`: read `git.go` and `store.go`; fail if either contains `exec.Command("git"`.
4. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestFactoryGitHelpersDelegate` as above.
- `factory test internal/factory` (existing git tests such as gate_cache_test.go's treeKey use keep passing), then the full gate.

## Constraints
- ~60 changed lines, mostly deletions, in git.go, store.go and the new test.
- Don't touch: call sites of these helpers.
