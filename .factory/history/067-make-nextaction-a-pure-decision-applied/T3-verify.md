Verdict: PASS

## AC check
- AC1: ✅ TestNextActionIsPure (groom_test.go:274): building item with pending rerun_from='abc' and T1 verified → nextAction returns d.reset='abc', d.judging, d.label='judge'; asserts status still 'building' and rerun_from still 'abc'. Non-tautological: reintroducing the old inline reset would clear rerun_from and fail, reintroducing setStatus('judging') would fail the status assert. Code confirms nextAction(it) has no dry flag and contains no r.log/r.block/s.exec/s.setStatus/s.needsYou/s.event/gitRun calls (grep clean over scheduler.go:237-326).
- AC2: ✅ TestApplyMovesToJudging (groom_test.go:291): rerun_from='' + verified → apply(it, nextAction(it)) leaves item 'judging' and returns a != nil with label 'judge'; fails if apply drops the judging branch or stops returning d.job. launch applies decisions (scheduler.go:185); dryRun prints d.label or '-' (runner.go:124-128). Old dry-run labels are preserved branch-by-branch (judge/plan/fix/verify/build/stale/rescope/needs you/merge; merging-paused now label "" → prints "-", same as old nil action). The stale-after-refresh block no longer also returning a build job is the intentional fix the packet mandates.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/scheduler.go:259`: decision has one block slot, so d.block from a failed Fixes≥2 task is overwritten at scheduler.go:281 (`d.block, d.blockNote = sd.block, sd.blockNote`) when the runnable task's staleGate also blocks. Scenario: T1 failed fixes=2, T2 todo whose packet is stale-after-refresh → tick applies only the T2 block; T1 stays 'failed' in DB this tick (old code exec'd its block immediately). Self-heals next tick (staleGate no longer fires for the now-blocked T2, d.block=1 applies), so no permanent divergence; packet prescribed this shape. Fix if desired: collect blocks in a slice, or apply plain blocks before the stale branch overwrites.
- [nit] `internal/factory/scheduler.go:246`: the judge action's captured `it` is the pre-judging item (old code passed the reloaded judging item); harmless — judgeJob reloads at jobs.go:278, and agent/runJob/tag use only ID/Slug/worktree, never Status.

Scope: diff touches only decision.go, scheduler.go, runner.go + 3 test files; jobs.go/merge.go/agent.go untouched. Scheduler change is ~50 lines, within budget. No leftover debug code.

Tests: factory test internal/factory/groom_test.go PASS; next_action_test.go PASS; gate (format, lint, test, build) PASS.
