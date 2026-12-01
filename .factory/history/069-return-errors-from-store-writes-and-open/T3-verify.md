Verdict: PASS

## AC check
- AC2: ✅ TestOpenStoreErrMissingDB (store_err_test.go:85) calls openStoreErr(t.TempDir(), false), asserts nil store and err containing "no factory db in"; store.go:143 returns exactly fmt.Errorf("no factory db in %s (run `factory init`)", root). Fails if the error is swallowed or the old exiting form returns.
- AC3: ✅ TestStoreGoDoesNotExit (exit_test.go:58) passes; exitingCalls parses cmd_must.go for all FuncDecl names, then ast.Inspects store.go for Ident calls die/check/<wrapper>, SelectorExpr Sel matching a wrapper, and os.Exit. Not tautological: re-adding check(err), die(...), cur(), openStore(...) or s.needsYou(...) to store.go is flagged (die/check hardcoded; all five exiting wrappers now live in cmd_must.go); a parse failure of either file is t.Fatalf, so no vacuous pass.

## Evidence
- factory test internal/factory/exit_test.go and .../store_err_test.go: PASS (ok factory/internal/factory in logs 3001191/3001262/3001367).
- factory gate --item 69 --task 3: GATE PASS (format, lint, test, build).
- Diff scope: only cmd_must.go (+20), exit_test.go (+62, packet-mandated), store.go (+28/-18), store_err_test.go (+10). git.go, cmd_pm.go, scheduler.go, jobs.go, merge.go, integration.go and other tests untouched; no hasColumnErr added; migrate keeps its name.

## Findings
- [nit] internal/factory/store_err_test.go:86: asserts only the "no factory db in" substring, not the full "no factory db in <root> (run `factory init`)" message. The packet prescribed exactly this assertion, so accepted; a message-text guard would be stronger.

Note (not a finding): the packet's `factory test internal/factory` invocation fails ("no Go files in .../internal") because this repo's test_focused gate command treats its argument as a test-file path (dirname/basename split). Runner convention, not a defect of the commit; file-scoped runs and the full suite pass.
