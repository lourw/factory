Drive the scheduler loop end-to-end inside `go test`: TestRunMergesTwoTaskFeature
runs the real cmdRun in-process against a built factory binary and
test/e2e/stub-agent.sh, taking a ready 2-task feature to merged with exactly one
`feat(core):` squash commit on the factory branch (skipped under -short).
TestNextActionDry tables nextAction's dry-mode decisions
(plan/build/verify/fix/rescope/judge/merge/needs-you) and pins that labeling
never writes to the DB.
