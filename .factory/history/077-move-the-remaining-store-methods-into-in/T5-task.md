## Goal
Move the aggregate read queries behind `cmdStats`/`printAgentStats` and the two per-item agent_runs aggregates (cmd_pm.go, merge.go) into internal/store as error-returning read methods. Printing stays in internal/factory; AC1's "agent-run and gate-run rows read only through internal/store" needs these.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_gate.go:372-401` (`cmdStats`: merged-ts lead-time query at 378, tasks summary at 387, recent gate_runs summary at 391).
- `internal/factory/cmd_gate.go:430-490` (`printAgentStats`: per-agent rows at 433, tools rows at 449, merged-item costs at 470).
- `internal/factory/cmd_pm.go:190-200` and `internal/factory/merge.go:205-225`: the per-item `agent_runs` aggregates (best-effort: errors are currently swallowed).
- `internal/factory/store_err_test.go:30-48`: closed-db test style.

## Do
- Create `internal/store/stats.go` (package store), SQL byte-identical to the queries above:
  - `MergedAt(itemID int) (float64, error)` — `SELECT COALESCE(max(ts),0) FROM events WHERE item_id=? AND kind='status' AND msg LIKE 'merged%'`.
  - `TaskTotals() (count, fixes, blocked int, err error)`.
  - `RecentGateStats(limit int) ([]GateStat, error)` — `type GateStat struct { Name string; Runs int; Pass, Secs float64 }` (inner `ORDER BY id DESC LIMIT ?` stays in SQL; factory passes 200).
  - `AgentRunStats() ([]AgentStat, error)` — `type AgentStat struct { Agent string; Runs int; Cost, Secs, In, Out float64 }`.
  - `AgentRunTools() ([][2]string, error)` — agent + tools string rows.
  - `MergedItemCosts() ([]float64, error)`.
  - `RunTotals(itemID int) (runs int, cost, secs, input, output, started float64, err error)` — per-item agent_runs sums; `started` is `COALESCE(min(ts-secs),0)` (cmd_pm uses runs/cost/secs, merge uses runs/cost/started; history will reuse later).
- `cmd_gate.go`: `cmdStats` and `printAgentStats` call these and `check(err)` exactly where they do today (they already `check(err)` on each query); formatting lines untouched — plain stats output must stay byte-identical (`%.2f`, `avg=` etc.).
- `cmd_pm.go:196` and `merge.go:215`: call `RunTotals`, keep the existing best-effort semantics (ignore err, same output when runs==0).

## Verify
- Add `TestStatsReadMethodsClosedDB` in `internal/factory/store_err_test.go`: after `s.db.Close()`, each new method (via `s.Store.X`) returns non-nil error.
- Add `TestRunTotalsAggregates` in the same file: insert two `agent_runs` rows for one item like `review_test.go:16-17` does, assert `RunTotals` sums runs/cost/secs and `started == min(ts-secs)`.
- `factory test internal/factory/store_err_test.go` then the full gate; existing stats-touching tests must stay green.

## Constraints
- Expected size: ~120 changed lines across 4 files. Much bigger → stop and report.
- `factory stats` plain output is parsed by agents/e2e — byte-identical, including which lines print when counts are 0.
- Don't touch: history.go (its copy of the aggregate moves in T7), stale.go, cmd_doc.go, layering_test.go.

## Out of scope
- Caching or restructuring the stats output. Making cmdStats itself return errors (it is a command; `check(err)` stays).
