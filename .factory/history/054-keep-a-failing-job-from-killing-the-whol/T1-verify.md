Verdict: PASS

## AC check
- AC1: ✅ TestRunJobCrashDoesNotExit (internal/factory/jobcrash_test.go:10) reproduces the bug (a die that os.Exits kills the test binary outright) and passes post-fix. It would also fail if runJob stopped recovering, stopped sending r.done (1s select timeout), or changed the "job crashed" log line — non-tautological. `factory test internal/factory/jobcrash_test.go` → PASS; `factory gate --item 54 --task 1` → PASS (cache keys are tree-hash bound, cmd_gate.go:166-174, so valid for this tree).

## Findings
None blocking. Verified against packet:
- store.go:98-103 dieError type + die panics via fmt.Sprintf, no print/exit; check untouched (store.go:105-109).
- main.go:204-219 handleDie re-panics non-dieError, prints errLine + exit 1 for dieError → normal-command stderr output ("factory: <msg>", exit 1) unchanged; die's only other consumers reach Main via command funcs (the one other goroutine, detach.go:91, never calls die), and no stray recover() swallows the sentinel.
- run.go:360-372 defer order correct (done-defer declared first ⇒ runs last, recover runs first); launch call site replaced (run.go:409), go-statement arg evaluation makes it loop-var safe.
- Scope: 4 files, ~57 non-test lines; no touches to nextAction/buildJob/verifyJob/judgeJob/park sites.

Note (not a finding): the packet's `factory test internal/factory` fails because test_focused substitutes its arg as a file path; the file form passes and the gate's full `test` check covers the package.
