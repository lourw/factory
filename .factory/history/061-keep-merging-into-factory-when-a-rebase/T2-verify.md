Verdict: PASS

## AC check
- AC2: ✅ TestSummaryShowsFactoryConflict (run_summary_test.go:69) asserts "needs you: factory conflicts with main: a.go" in captured summary output; TestHeaderShowsFactoryConflict (board_header_test.go:84) asserts plainHeader first line suffix " | <conflict>" and styledHeader contains tui.Yellow.S(conflict). Both fail if the segments are removed; assertions are on real function output, not tautological.

## Implementation review
- run.go:1608-1610: note logged after mergePaused, before stopping block, exactly as packet specifies.
- cmd_human.go:100 conflict added to string field group; :121 h.conflict = s.factoryConflict(); :138-140 plain segment after run, before first "\n"; :158-160 styled yellow segment after run, before "\n".
- Existing header tests unchanged (diff additive only); syncFactory and board item list untouched; no scope creep, no debug leftovers. Size ~10 source lines, ~36 test lines, within budget.

## Test evidence
- factory test internal/factory/board_header_test.go -> PASS
- factory test internal/factory/run_summary_test.go -> PASS
- factory gate --item 61 --task 2 -> PASS format, lint, test, build

## Findings
- [nit] internal/factory/cmd_gate.go:272-281: the packet's combined command `factory test <fileA> <fileB>` exits 1 with "FAIL internal/factory [setup failed]" because cmdTest joins both paths into one go test invocation, which Go compiles as a synthetic two-file package missing package symbols. Each file passes alone and the full gate passes, so this is a pre-existing harness/template quirk, not introduced by this commit. Scenario: verifier copies the packet's combined verify command verbatim -> spurious FAIL. Fix: document per-file invocation, or have cmdTest expand multiple test files into separate runs.
