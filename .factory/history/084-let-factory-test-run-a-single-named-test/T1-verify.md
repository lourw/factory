Verdict: PASS

## AC check
- AC1: ✅ TestCmdTestRunPlaceholder asserts out == "a_test.go TestX\n"; TestCmdTestRunDefaultEmpty asserts "a_test.go \n" ('' default). Both fail if substitution breaks. `factory test internal/factory/test_cmd_test.go` → PASS.
- AC2: ✅ TestCmdTestRunWithoutPlaceholderDies recovers dieError and checks message; guard (cmd_gate.go:276-278) fires before any runCheck, message matches AC exactly. Fails if guard removed.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/cmd_gate.go:284`: `{run}` is replaced before `{}`, so a run name containing the literal `{}` is re-substituted. Scenario: test_focused `go test {run} {}`, `--run '{}'` → shellQuote yields `'{}'`, then `{}` replacement injects the file path into the run name. Packet prescribed this order and the reverse order has the mirror flaw; a single-pass replacement would be the robust fix.
- [nit] `internal/factory/test_cmd_test.go:28`: `TestX` passes through shellQuote unquoted, so no test proves unsafe names are quoted; add e.g. run=`Test A` expecting `'Test A'`.

Verified: gate --item 84 --task 1 → PASS (format, lint, test, build). Diff scope matches packet (9 + 1 + new test file); `{}` substitution untouched; no leftover debug code.
