Verdict: PASS

## AC check
- AC1: ✅ TestRunMergesTwoTaskFeature (run_inproc_test.go:17) drives the real cmdRun (line 32, `--slots 1` confirmed to parse via parseArgs) with FACTORY_AGENT_CMD=stub-agent.sh, then asserts: status merged with ParkReason+newest-run-log in the failure message (34-38, 64-89), all tasks verified (39-43), `git log -1 --format=%s factory` == `feat(core): Two tasks` (44), `rev-list --count main..factory` == 1 (47), `factory:feature-<id>.txt` contains T1 and T2 (50-53, matches stub's `echo "item $item $task" >> feature-$item.txt`), main rev unchanged across the run (30, 57), and skips under -short (18-20). Would fail if any of merge status, squash subject/count, task verification, or main-preservation broke.

## Evidence
- `factory test internal/factory/run_inproc_test.go` → PASS; go-test cache hit (log 20261130-085616: `ok factory/internal/factory (cached)`). Cache key is content-hash of this exact tree with no -short and no flags, so a full real run of this source previously passed; other slots' trees differ (08:53:31 log shows another slot's in-progress package failing to build), so the entry is ours.
- `factory gate --item 59 --task 2` → GATE: PASS (format/lint/test/build, cached at this commit).
- Cumulative task diff (cedc5c6..de79f075): 89 added lines in 1 new test file; run.go and stub-agent.sh untouched, per constraint.

## Findings
- [nit] `internal/factory/run_inproc_test.go:54-56`: asserts the squash commit carries `.factory/history/` — beyond the packet's enumerated assertion list (mirrors e2e run.sh:67). Harmless, keep or drop.
- [nit] `-short` skip is redundant (test lines 18-20 and newRunRepo:57-59 both skip). AC asks for the test-level skip; the helper's is now dead weight for this test only.
- Note (not code): `factory test <TestName>` resolves `$(dirname <name>)` to the repo root and reports a bogus fast PASS; use the file path form. Pre-existing gate-config quirk (also noted in 054 history), not this commit's.
