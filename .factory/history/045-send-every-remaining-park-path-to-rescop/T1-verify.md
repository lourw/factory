Verdict: PASS

## AC check
- AC1: ✅ `rg -n '\.park\('` over internal/factory shows zero hits in run.go/integration.go; the only remaining callers are cmd_human.go:410 and factory_test.go (both packet-allowed). Each swapped site verified by reading the diff: worktree/setup (run.go:413,421), nextAction closure (540-546, 614,616), planJob (931,943), judgeJob (1165-1172), merge/squash (1246,1257,1276,1285), integration gate (integration.go:29) → needsYou; stale-after-refresh (run.go:662) and refresh DECISION (run.go:675) → r.block, whose blocked-task write (run.go:1097) feeds the rescope routing proven by TestNextActionRescopesBlocked. `factory test run_test.go` PASS; `factory gate --item 45 --task 1` PASS (format/lint/test/build).

## Findings
- [nit] `internal/factory/run_test.go:72`: TestNoParkInRunner is a source-text scan; a future refactor that reintroduces park-like behavior without the literal `.park(` (e.g. a closure or renamed helper) would slip through, and it doesn't assert needsYou is actually invoked at each site. This is exactly the test the packet prescribed, and the per-site routing was confirmed by reading, so it is not blocking.

Notes: merge-path cleanup (`merge --abort`, `reset --hard`) untouched; reasons preserved; `park`/`needs-human` accepted in the same case in judgeJob (run.go:1164), planJob (929) and refreshJob (674) per Do items 2-3; Store.park left intact for cmd_human. ~34 changed lines in run.go, in budget. No scope creep, no leftover debug code.
