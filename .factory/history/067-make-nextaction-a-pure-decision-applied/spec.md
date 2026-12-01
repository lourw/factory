## Problem
`nextAction` (scheduler.go after the split) decides what an in-flight item needs next, but it also acts: it hard-resets the worktree for a pending rerun, moves items to judging, marks tasks blocked, parks items, and through `staleGate` remaps packet refs and edits the `held` map. A `dry` flag is threaded through both functions to suppress those effects for `factory run --dry-run`, so every branch has to remember to check it, and the decision can't be tested without side effects. The missing-packet scan is also written twice (in `nextAction` and in `planJob`).

## Acceptance criteria
- **AC1**: `nextAction(it)` takes no `dry` flag and changes nothing: for a building item with every task verified and a pending `rerun_from`, after calling it the item is still `building`, `rerun_from` is unchanged, and the returned decision says reset + judging with label `judge`
- **AC2**: `(r *runner) apply(it, d)` performs a decision: applying a judging decision moves the item to `judging` and returns the judge job; the live loop (`launch`) applies decisions and `dryRun` only prints `d.label` (or `-`)
- **AC3**: one helper `missingPackets(s, it, ts)` lists todo tasks without a packet (`["T2","T3"]`) and is the only place that scan exists; `nextAction` and `planJob` both use it

## Out of scope
- Changing what is decided: every branch keeps today's outcome and log text.
- Moving functions between files (done in the previous item).

## Assumptions
- Requires the run.go split item merged (scheduler.go, jobs.go exist). Packets are written against the current run.go (function names are stable; line numbers will differ). Items 043-046 replace the park paths with retry/rescope/needs-you; `factory stale`/refresh re-anchors these packets after they merge. Whatever the park-like branches do by then, the rule is the same: the decision records it, `apply` performs it.
