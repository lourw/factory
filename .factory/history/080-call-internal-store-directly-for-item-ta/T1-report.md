Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: deleted the five forwarders `itemErr`, `itemsErr`, `itemsWithStatusErr`, `taskErr`, `tasksErr`; rewrote the three in-file calls to the embedded `Item`/`Tasks`/`Items`
- `internal/factory/cmd_must.go`, `decision.go`, `jobs.go`, `runner.go`, `recover.go`, `merge.go`, `git.go`, `integration.go`, `scheduler.go`, `history.go`, `runstatus.go`: rewrote every `x.<wrapper>(` call site to the embedded method (`Item`, `Items`, `ItemsWithStatus`, `Task`, `Tasks`); no behaviour change
- `internal/factory/store_err_test.go`: call sites and assertion messages updated to the embedded method names
- `internal/factory/layering_test.go`: added `TestNoItemTaskForwarders`, which scans every non-test .go file in the package dir and fails if any of the five forwarder method definitions reappears
## Tests
- `TestNoItemTaskForwarders` in `internal/factory/layering_test.go`: fails on the wrappers (verified red before the deletion), passes with them gone
- `TestStoreLookupsReturnErrors` / `TestStoreListsReturnErrors` in `internal/factory/store_err_test.go`: same error assertions now exercised through the embedded methods
- `factory test internal/factory/layering_test.go`: PASS; `factory gate --item 80 --task 1`: PASS
## Follow-ups
- None. Other `*Err` wrappers (eventErr, setStatusErr, agentSessionsErr, runningJobsErr, etc.) were left untouched per the packet; they are covered by later tasks in item 80.
