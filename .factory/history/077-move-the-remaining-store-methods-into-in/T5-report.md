Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/stats.go` (new): error-returning stats read methods — `MergedAt`, `TaskTotals`, `RecentGateStats(limit)` + `GateStat`, `AgentRunStats` + `AgentStat`, `AgentRunTools`, `MergedItemCosts`, `RunTotals(itemID) (runs, cost, secs, input, output, started, err)` with `started = COALESCE(min(ts-secs),0)`. SQL byte-identical to the moved queries (the `ORDER BY id DESC LIMIT ?` window stays in SQL; factory passes 200).
- `internal/factory/cmd_gate.go`: `cmdStats` reads via `MergedAt`/`TaskTotals`/`RecentGateStats`, `printAgentStats` via `AgentRunStats`/`AgentRunTools`/`MergedItemCosts`, with `check(err)` exactly where each query had it (MergedAt stays best-effort per item, as before). Formatting lines untouched; plain stats output byte-identical.
- `internal/factory/cmd_pm.go`: the per-item "agents:" line now uses `RunTotals`, same best-effort semantics (`err == nil && runs > 0`).
- `internal/factory/merge.go`: `itemUsage` uses `RunTotals` (runs/cost/started), same `err != nil || runs == 0 → 0,0,0` behavior.
- `internal/factory/store_err_test.go`: added `TestStatsReadMethodsClosedDB` and `TestRunTotalsAggregates`.
## Tests
- `TestStatsReadMethodsClosedDB` in `internal/factory/store_err_test.go`: all seven new methods return non-nil errors on a closed db (written first, failed to compile, then passed).
- `TestRunTotalsAggregates` in `internal/factory/store_err_test.go`: two agent_runs rows (as review_test.go inserts) sum to runs=2, cost=1.75, secs=90, started=940 (min(ts-secs)).
- `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 77 --task 5` PASS (format, lint, test, build) — existing stats/e2e tests stay green.
## Follow-ups
- `RunTotals`'s combined SELECT (six sums) is a superset of the two moved per-item queries, so it is not byte-identical to either; each moved column expression is verbatim incl. the COALESCE defaults. input/output use the printAgentStats token expressions (`input_tokens+cache_read+cache_creation`, `output_tokens`) with `COALESCE(sum(...),0)`; unused by today's callers, kept for the packet's "history will reuse later".
- history.go's copy of the aggregate left in place per packet (moves in T7).
