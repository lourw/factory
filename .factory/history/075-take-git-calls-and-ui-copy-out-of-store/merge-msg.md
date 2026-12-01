Move nextStep/next/nextFor out of store.go into ui.go, and split
markRerun into rerunPlan (git.go: compute affected tasks and rerun
base from git) plus resetTasksErr (store.go: row writes only).
Add TestStoreGoHasNoGitOrUI so git calls and UI copy can never
creep back into store.go. Behavior unchanged; rerun and groom
tests pass as-is.
