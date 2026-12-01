Verdict: PASS

## AC check
- AC1: ✅ Open + all 12 methods exported and error-returning (store.go:94-393). TestOpenAndItemLookups covers open, item insert/lookup, and `no item '999'` (store_test.go:67). TestTasksSetStatusAndDocs covers task insert/lookup (`Task`/`Tasks`, T1/1/T7 refs), SetStatus (event row, unchanged-status early return, `bad status`), and PutDoc/GetDoc round-trip with missing-doc → ("", nil). Focused test passes; full gate (format/lint/test/build) passes.
  - Non-tautology spot-checks: dropping the unchanged-status early return makes event count 2 → test fails (store_test.go:157-165); breaking GetDoc's ErrNoRows mapping fails store_test.go:175-178.

## Constraint checks
- Commit f6a9916 touches only internal/store/{store.go,store_test.go}; internal/factory untouched.
- statuses, taskRe, taskCols, scanTask, taskNErr, and all error strings ("no task T%d in %s", "bad status '%s' (one of: %s)", "bad task ref '%s' (use T3 or 3)") byte-identical to internal/factory/store.go:46/58/541-565/504.
- PutDoc SQL byte-identical to putDocErr (factory store.go:700-702); GetDoc uses the packet's specified ErrNoRows→("", nil) deviation.
- No gitx/tui/os/exec imports, no os.Exit in the package; gofmt/lint clean via gate.

## Findings
- [nit] `internal/store/store.go:382`: GetDoc's non-ErrNoRows error path (`return "", err`) has no test in this package (original had closed-db coverage in internal/factory/store_err_test.go:62). Scenario: a broken docs table would still be caught by callers, but a regression swallowing that error into ("", nil) would pass current tests. Fix: add a closed-db GetDoc case later (T3/T6 cleanup).

175 changed lines vs packet's ~100 estimate; every line maps to a listed Do/Verify item, so no scope creep.
