Verdict: PASS

## AC check
- AC3: ✅ TestFactoryGitHelpersDelegate (internal/factory/layering_test.go) reads git.go and store.go and fails on `exec.Command("git"`. rg confirms zero occurrences in either file; the only exec.Command left in git.go:385 is the bash hook runner (not git). All 14 helpers (gitRun, gitOut, findRoot, worktreeTop, branchExists, isAncestor, treeKey, isClean, gitPathExists, rebaseInProgress, mergeInProgress, conflictedFiles, worktreeOwners, removeWorktree) are one-statement delegations to gitx. Delegation targets in internal/gitx/gitx.go are verbatim copies of the removed bodies (same env: GIT_EDITOR/GIT_MERGE_AUTOEDIT, GIT_INDEX_FILE temp index, same error wrapping in Out), so behavior is preserved.

## Test evidence
- factory test ./internal/factory/... → PASS
- factory test TestFactoryGitHelpersDelegate → PASS (guard test runs)
- factory gate --item 74 --task 2 → PASS (format, lint, build, test)

## Findings
- [nit] Packet's verify command `factory test internal/factory` errors with `./internal [setup failed]` (pattern resolves to the Go-file-less ./internal dir); `./internal/factory/...` works. Packet/runner invocation quirk, not a code defect.
- Non-blocking notes checked: test is not tautological (fails if direct git spawn is reintroduced; Fatalf on missing files); only the 3 packet-scoped files changed, call sites untouched; git.go keeps os/exec/syscall/crypto imports, all still used (git.go:228, 385).

VERDICT: PASS
TASK: T2
BLOCKING: 0
TOP: none
