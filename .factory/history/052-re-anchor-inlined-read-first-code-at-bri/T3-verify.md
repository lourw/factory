Verdict: PASS

## AC check
- AC3: ✅ TestBudgetPlanBrief (budget_test.go:23-26) asserts claude budgetFor(s).Reading contains "whole files only under ~200 lines" and does not contain "if useful". Reverting the string fails both assertions — not tautological.

## Evidence
- budget.go:22 now reads `large: ~100-line windows; whole files only under ~200 lines; stay in scope` — tells agents to read windows and caps whole files at ~200 lines.
- Packet constraints held: diff is 2 files, 5 insertions / 1 deletion (~8-line budget); opencode string untouched; agents/ untouched.
- ≤90-char constraint: new string is 74 chars, and brief_pass2_test.go:39-43 enforces ≤90 for both backends, so it's test-guarded.
- `factory test internal/factory/budget_test.go`: PASS. `factory gate --item 52 --task 3`: PASS (format, lint, test, build).

## Findings
- [nit] internal/factory/budget_test.go:24: the new assertion proves the "whole files only under ~200 lines" clause but not the "~100-line windows" clause; the string could lose "windows" wording without failing. Not blocking — AC's core intent (stop encouraging whole-file reads) is covered.
