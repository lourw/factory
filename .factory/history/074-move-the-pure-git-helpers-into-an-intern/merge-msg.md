Move the pure git process helpers out of internal/factory into a new
internal/gitx package: 14 exported helpers (Out, Run, BranchExists,
IsAncestor, TreeKey, IsClean, PathExists, RebaseInProgress,
MergeInProgress, ConflictedFiles, WorktreeOwners, RemoveWorktree,
FindRoot, Top), extracted verbatim so behaviour is unchanged.

gitx imports only the standard library, breaking the old coupling of
git plumbing to the store. factory's git.go/store.go helpers are now
one-line delegations, guarded by TestFactoryGitHelpersDelegate, and
gitx is covered by tests against a temporary repo.
