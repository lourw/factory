Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/requires_test.go`: `TestSummaryWaiting` called `newRunner(s, 1, 1)`; upstream `refactor(run): Merge --features into --slots` reduced `newRunner` to `(s *Store, slots int)`, breaking vet on the merged tree. Changed the call to `newRunner(s, 1)`.
## Tests
- `TestSummaryWaiting` in `internal/factory/requires_test.go`: proves the summary still prints the `waiting (1):` block with `  002 B: waits on 001` before `remaining:` with the merged 2-arg `newRunner`; verified via `factory test internal/factory/requires_test.go` (PASS) then `factory gate --item 39 --task 3` (all four checks PASS).
## Follow-ups
- None. The waiting block in `summary()` and `waitingNote`/`requiresLine` survived the merge intact; the only breakage was the stale 3-arg call in the test.
