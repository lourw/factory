Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/history.go`: added `HistoryRunTotals(itemID)` — the original export aggregate query byte-identical (`COALESCE(sum(input_tokens),0)`, no cache columns, no `min(ts-secs)`), scan types matching `historyUsage` (runs int, cost/secs float64, input/output int).
- `internal/factory/history.go`: `historyWriteItem` uses `HistoryRunTotals` instead of `RunTotals` (which sums `input_tokens+cache_read+cache_creation` and inflated exported `usage.input_tokens`); dropped the now-unneeded `int()` conversions.
- `internal/factory/history_test.go`: added `TestHistoryExportInputTokensExcludesCache` — inserts an agent_run with nonzero cache_read/cache_creation (1500 input + 50000 cache_read + 300 cache_creation) and asserts exported item.json `usage.input_tokens` is 1500, output 20.
## Tests
- `TestHistoryExportInputTokensExcludesCache` in `internal/factory/history_test.go`: proves the export excludes cache tokens; failed before the fix (got 51800), passes after.
- `internal/factory/history_test.go` full file passes unchanged (round-trip, write, determinism).
- Full gate PASS incl. `TestOnlyStoreGoTouchesDB` (AC3 still holds — new method lives in internal/store; no new `s.db` use in internal/factory).
## Follow-ups
- None. The [nit] about folding GateRowsFull/GateCount into a future stats cleanup needs no action per the finding.
