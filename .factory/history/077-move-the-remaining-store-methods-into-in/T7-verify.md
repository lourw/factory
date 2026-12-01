Verdict: PASS

## AC check
- AC3: ✅ TestOnlyStoreGoTouchesDB (internal/factory/layering_test.go:26) ReadDir(".") over internal/factory, skips store.go and *_test.go, fails listing any other *.go containing `s.db`, with the exempt-test-files comment as specified. `factory test TestOnlyStoreGoTouchesDB` passes; independent grep confirms only store.go (allowed) and *_test.go (exempt) reference s.db. Not tautological: reintroducing s.db in any non-test file would fail it.

## Evidence
- SQL byte-identical to base (519ba34): DocsAll, GateRowsFull, GateCount, EventsAll, and HistoryRunTotals all match the original queries exactly.
- history.go import block wrapped in s.Store.Tx with txExec→tx.Exec keeping accumulate-then-return-error; history_project.go uses GateRowsFull/GateCount; only the packet-listed files were touched.
- fix-1 commit (59a45f7) is a correct regression fix: the first T7 commit exported usage via RunTotals, which sums input_tokens+cache_read+cache_creation (internal/store/stats.go:113), while the original export summed only input_tokens. HistoryRunTotals restores byte-identical export output.
- New TestHistoryExportInputTokensExcludesCache is discriminating: inserts cache_read=50000/cache_creation=300 and asserts exported InputTokens==1500; reverting to RunTotals would yield 51800 and fail.
- factory test internal/factory/history_test.go PASS; factory test internal/factory/layering_test.go PASS; factory gate --item 77 --task 7 PASS (format, lint, test, build).

## Findings
- [nit] internal/store/history.go:31: HistoryRunTotals deviates from the packet's literal "the item aggregate becomes RunTotals", and total churn (~236 lines across 5 files over both T7 commits) exceeds the ~120-line estimate. The deviation is justified — RunTotals includes cache columns and would have violated the byte-identical-export constraint — and is documented in the method comment, but should be called out in the task report.
