Verdict: PASS

## AC check
- AC1: ✅ Agent-run/gate-run reads in the moved scope now go through internal/store methods returning errors (`internal/store/stats.go`, all 7 methods return err). Writes remain in `internal/store/runs.go` / `gate.go`; `rg` shows no raw `s.db.Query/Exec` against the four tables in internal/factory except history.go (explicitly T7) and tests. `runGate` returns `error` (`internal/factory/cmd_gate.go:135`, caller at :250) and closed-DB coverage exists in `TestGateStoreErrors` plus the new `TestStatsReadMethodsClosedDB` (store_err_test.go:211) which asserts non-nil err for all seven new methods after `s.db.Close()`.

## Evidence
- `TestRunTotalsAggregates` (store_err_test.go:236) inserts rows (ts=1000,secs=60) and (ts=1600,secs=30), asserts runs=2, cost=1.75, secs=90, started=940 — fails if min(ts-secs) or sums regress; not tautological.
- SQL byte-identical for MergedAt/TaskTotals/RecentGateStats/AgentRunStats/AgentRunTools/MergedItemCosts vs removed code (diff compared line-by-line); RunTotals is the packet's union of cmd_pm/merge queries plus input/output sums as specified.
- Printf format strings in cmdStats/printAgentStats untouched; `if c > 0`, empty-lines-print-nothing, and `len(costs) > 0` guards preserved → plain stats output unchanged.
- cmd_pm.go / merge.go keep best-effort semantics (`err == nil && runs > 0` / `err != nil || runs == 0`), and value positions map correctly (secs=3rd, started=6th).
- Only 5 files touched; history.go, stale.go, cmd_doc.go, layering_test.go untouched. Size (~62 changed lines in 4 existing files + 120-line new stats.go) matches the ~120 estimate.
- `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 77 --task 5` PASS (format, lint, test, build).

## Findings
- [nit] internal/factory/store_err_test.go:211: `TestStatsReadMethodsClosedDB` leaves the db closed while `newTestStore`'s cleanup likely closes it again; harmless (second Close error ignored) but a dedicated fixture would be cleaner. No behavioral risk.
