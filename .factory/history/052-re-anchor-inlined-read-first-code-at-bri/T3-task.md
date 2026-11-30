## Goal
The claude budget's Reading rule stops encouraging whole-file reads.

## Read first (only these; use the line ranges)
- `internal/factory/budget.go:14-25`: budgetFor; the claude return is on line 22
- `internal/factory/budget_test.go:8-31`: TestBudgetPlanBrief (expects the "large: " prefix)
- `internal/factory/brief_pass2_test.go:39-44`: Reading text must stay ≤90 chars

## Do
1. In budget.go replace the claude Reading string `"large: read whole files if useful; stay in scope"` with `"large: ~100-line windows; whole files only under ~200 lines; stay in scope"`.
2. In TestBudgetPlanBrief, after the loop, add: with `FACTORY_BACKEND=claude`, `budgetFor(s).Reading` contains "whole files only under ~200 lines" and doesn't contain "if useful".

## Verify
- Extend `TestBudgetPlanBrief` in `internal/factory/budget_test.go` as above.
- `factory test internal/factory/budget_test.go` must pass, then the full gate.

## Constraints
- ~8 changed lines across 2 files.
- Don't touch the opencode string.

## Out of scope
- Agent prompt files under agents/
